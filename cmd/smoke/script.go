//go:build !js

package main

import (
	"fmt"
	"image"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/zsrv/goscape-client/pkg/jagex2/client"
	"github.com/zsrv/goscape-client/pkg/jagex2/platform"
)

// script is the scripted user. Its methods may only be called from run (the
// script goroutine); see backend for why that is safe.
type script struct {
	c     *client.Client
	b     *backend
	out   string // directory for frames
	start time.Time

	failed   []string // steps that failed
	findings []string // things no step asked for: a dropped connection, a reconnect

	expectInGame bool // between a completed login and the next logout click
	stream       any  // the connection of the last login, to notice a silent reconnect
	shots        int
}

// logf prints one line of the step log. Every line starts with "SMOKE" so it
// can be told from what the client itself prints.
func (s *script) logf(format string, args ...any) {
	fmt.Printf("SMOKE %7.2fs poll %5d  %s\n", time.Since(s.start).Seconds(), s.b.polls, fmt.Sprintf(format, args...))
}

func (s *script) fail(step, format string, args ...any) {
	msg := step + ": " + fmt.Sprintf(format, args...)
	s.failed = append(s.failed, msg)
	s.logf("FAIL %s", msg)
	s.shot("fail-" + step)
}

func (s *script) finding(format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	s.findings = append(s.findings, msg)
	s.logf("FINDING %s", msg)
}

// step hands evs to the client as the input of this pass of its loop and
// returns at the next pass, after the client has run its logic and drawn.
func (s *script) step(evs ...platform.Event) {
	s.b.yield <- evs
	<-s.b.resume
	s.watch()
}

// watch notices what a user would see happen without asking for it.
func (s *script) watch() {
	if !s.expectInGame {
		return
	}
	if !inGame(s.c) {
		s.expectInGame = false
		s.finding("the client left the game by itself (login message %q / %q)", s.c.LoginMessage0, s.c.LoginMessage1)
		return
	}
	if cur := connection(s.c); cur != s.stream {
		s.stream = cur
		s.finding("the client replaced its connection while in game (a reconnect after \"Connection lost\")")
	}
}

func (s *script) wait(passes int) {
	for range passes {
		s.step()
	}
}

// until runs passes until cond holds; false after maxPasses (50 a second).
func (s *script) until(maxPasses int, cond func() bool) bool {
	for range maxPasses {
		if cond() {
			return true
		}
		s.step()
	}
	return cond()
}

func (s *script) move(x, y int) {
	s.step(platform.MouseMove{X: x, Y: y})
}

func (s *script) press(x, y, button int) {
	s.step(platform.MouseMove{X: x, Y: y})
	s.step(platform.MouseButton{X: x, Y: y, Button: button, Pressed: true})
	s.step(platform.MouseButton{X: x, Y: y, Button: button, Pressed: false})
}

func (s *script) click(x, y int)  { s.press(x, y, 1) }
func (s *script) rclick(x, y int) { s.press(x, y, 2) }

// typeText types printable characters, a few per pass.
func (s *script) typeText(text string) {
	var evs []platform.Event
	for _, r := range text {
		evs = append(evs, platform.CharInput{Rune: r})
		if len(evs) == 8 {
			s.step(evs...)
			evs = nil
		}
	}
	if len(evs) > 0 {
		s.step(evs...)
	}
}

func (s *script) key(k platform.Key) {
	s.step(platform.KeyPress{Key: k, Down: true})
	s.step(platform.KeyPress{Key: k, Down: false})
}

// say types a line into the chat box and sends it.
func (s *script) say(line string) {
	s.typeText(line)
	s.key(platform.KeyReturn)
	s.wait(2)
}

// plain strips the client's colour tags ("@whi@", "@lre@") from menu text.
func plain(text string) string {
	var sb strings.Builder
	for {
		i := strings.IndexByte(text, '@')
		if i < 0 || i+4 >= len(text) || text[i+4] != '@' {
			sb.WriteString(text)
			return sb.String()
		}
		sb.WriteString(text[:i])
		text = text[i+5:]
	}
}

// menu is the client's current menu, bottom entry ("Cancel") first.
func (s *script) menu() []string {
	opts := make([]string, s.c.MenuSize)
	for i := range opts {
		opts[i] = plain(s.c.MenuOption[i])
	}
	return opts
}

func (s *script) menuIndex(want string) int {
	// the top entry is the last one: prefer it
	for i := s.c.MenuSize - 1; i >= 0; i-- {
		if strings.Contains(plain(s.c.MenuOption[i]), want) {
			return i
		}
	}
	return -1
}

// look is the script's eye for interfaces: the menu the client builds with
// the mouse at (x, y). It asks the client's own input handler instead of
// moving the mouse there and waiting a pass, so that a whole panel can be
// searched for a button at once. Only for the interface areas: the options of
// the 3D view come from what was under the mouse when the scene was drawn.
func (s *script) look(x, y int) (opts []string) {
	c := s.c
	if c.MenuVisible {
		return nil
	}
	// The client's mouse sampler does not see this: it reads the position the
	// input handlers publish.
	mx, my := c.MouseX, c.MouseY
	c.MouseX, c.MouseY = x, y
	c.HandleInput()
	opts = s.menu()
	c.MouseX, c.MouseY = mx, my
	c.HandleInput()
	return opts
}

// find searches the area r of the window for a point whose menu has an entry
// containing want.
func (s *script) find(r image.Rectangle, want string) (x, y int, ok bool) {
	for y := r.Min.Y + 2; y < r.Max.Y; y += 4 {
		for x := r.Min.X + 2; x < r.Max.X; x += 4 {
			if slices.ContainsFunc(s.look(x, y), func(o string) bool { return strings.Contains(o, want) }) {
				// step inside the button: (x, y) is its first hit, near its top-left corner
				if slices.ContainsFunc(s.look(x+4, y+4), func(o string) bool { return strings.Contains(o, want) }) {
					return x + 4, y + 4, true
				}
				return x, y, true
			}
		}
	}
	return 0, 0, false
}

// options lists every menu entry found anywhere in r (for the log).
func (s *script) options(r image.Rectangle) []string {
	var all []string
	for y := r.Min.Y + 2; y < r.Max.Y; y += 6 {
		for x := r.Min.X + 2; x < r.Max.X; x += 6 {
			for _, o := range s.look(x, y) {
				if o != "Cancel" && !slices.Contains(all, o) {
					all = append(all, o)
				}
			}
		}
	}
	return all
}

// choose picks the menu entry containing want with the mouse at (x, y): a
// left click when it is the top entry, otherwise a right click and a click on
// its row of the menu.
func (s *script) choose(x, y int, want string) bool {
	c := s.c
	s.move(x, y)
	s.wait(3) // one pass draws the scene with the mouse there, the next builds the menu
	i := s.menuIndex(want)
	if i < 0 {
		return false
	}
	if i == c.MenuSize-1 && !(c.MouseButtonsOption == 1 && c.MenuSize > 2) {
		s.click(x, y)
		return true
	}
	s.rclick(x, y)
	if !s.until(10, func() bool { return c.MenuVisible }) {
		return false
	}
	i = s.menuIndex(want)
	if i < 0 {
		s.move(1, 1) // away from the menu: it closes
		s.wait(2)
		return false
	}
	// the menu's position is relative to the area it was opened in
	origin := viewport.Min
	switch c.MenuArea {
	case 1:
		origin = sidebar.Min
	case 2:
		origin = chatbox.Min
	}
	s.click(origin.X+c.MenuX+c.MenuWidth/2, origin.Y+c.MenuY+31+(c.MenuSize-1-i)*15-5)
	return true
}

// shot saves the frame on screen; r limits it to a part of the window.
func (s *script) shot(name string, r ...image.Rectangle) {
	var rect image.Rectangle
	if len(r) > 0 {
		rect = r[0]
	}
	s.shots++
	name = fmt.Sprintf("%02d-%s", s.shots, name)
	if err := s.b.save(s.out, name, rect); err != nil {
		fmt.Fprintln(os.Stderr, "smoke: frame not saved:", err)
		return
	}
	s.logf("frame %s.png", name)
}
