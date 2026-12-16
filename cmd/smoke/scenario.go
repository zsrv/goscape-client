//go:build !js

package main

import (
	"fmt"
	"image"
	"slices"
	"strconv"
	"strings"

	"github.com/zsrv/goscape-client/pkg/jagex2/client"
	"github.com/zsrv/goscape-client/pkg/jagex2/platform"
)

const (
	tabInventory = 3
	tabLogout    = 10
)

func (s *script) ok(step, format string, args ...any) {
	s.logf("OK   %s: %s", step, fmt.Sprintf(format, args...))
}

// pos is the player's absolute tile.
func (s *script) pos() (x, z int) {
	c := s.c
	if c.LocalPlayer == nil {
		return -1, -1
	}
	return c.SceneBaseTileX + c.LocalPlayer.X>>7, c.SceneBaseTileZ + c.LocalPlayer.Z>>7
}

func (s *script) posString() string {
	x, z := s.pos()
	return strconv.Itoa(x) + "," + strconv.Itoa(z)
}

// project is where a scene point (1/128 tile, height above the ground) is
// drawn in the window; ok is false when it is outside the 3D view.
func (s *script) project(x, z, height int) (sx, sy int, ok bool) {
	c := s.c
	c.ProjectFromGround2(z, x, height)
	if c.ProjectX < 8 || c.ProjectY < 8 || c.ProjectX > viewport.Dx()-8 || c.ProjectY > viewport.Dy()-8 {
		return 0, 0, false
	}
	return viewport.Min.X + c.ProjectX, viewport.Min.Y + c.ProjectY, true
}

// login fills in the title screen's login box and presses Login.
func (s *script) login(step, user, pass string) bool {
	c := s.c
	w, h := c.ScreenWidth, c.ScreenHeight
	if !s.until(500, func() bool { return !inGame(c) }) {
		s.fail(step, "still in game")
		return false
	}
	if c.TitleScreenState == 0 {
		s.click(w/2+80, h/2+40) // "Existing User"
	}
	if !s.until(100, func() bool { return c.TitleScreenState == 2 }) {
		s.fail(step, "the login box did not open (title state %d)", c.TitleScreenState)
		return false
	}
	s.click(w/2, h/2+8) // the username line
	for range len([]rune(c.Username)) {
		s.key(platform.KeyBackspace)
	}
	s.typeText(user)
	s.key(platform.KeyReturn) // on to the password line
	for range len([]rune(c.Password)) {
		s.key(platform.KeyBackspace)
	}
	s.typeText(pass)
	s.wait(2)
	if c.Username != user || c.Password != pass {
		s.fail(step, "typed %q / %q, the box holds %q / %q", user, pass, c.Username, c.Password)
		return false
	}
	s.shot(step + "-box")
	s.click(w/2-80, h/2+70) // "Login"
	if !s.until(1500, func() bool { return inGame(c) }) {
		s.fail(step, "not logged in: %q / %q", c.LoginMessage0, c.LoginMessage1)
		return false
	}
	s.expectInGame = true
	s.stream = connection(c)
	if !s.until(1500, func() bool { return c.SceneState == 2 && c.LocalPlayer != nil }) {
		s.fail(step, "logged in, but the scene was not built (scene state %d)", c.SceneState)
		return false
	}
	s.wait(50)
	s.ok(step, "in game as %q at %s, level %d; %d npcs and %d players in view", user, s.posString(), c.CurrentLevel, c.NPCCount, c.PlayerCount)
	return true
}

// logout opens the logout tab and presses its button.
func (s *script) logout(step string) bool {
	c := s.c
	s.click(tabCentre[tabLogout].X, tabCentre[tabLogout].Y)
	s.wait(5)
	// the logout tab is a text and one button, whose menu entry is the default "Ok"
	buttons := s.options(sidebar)
	if sideTab(c) != tabLogout || len(buttons) != 1 {
		s.fail(step, "the logout tab is not one button (tab %d shown, tab interfaces %v); it offers %q", sideTab(c), c.TabInterfaceID, buttons)
		return false
	}
	x, y, _ := s.find(sidebar, buttons[0])
	at := s.posString()
	// The server refuses a logout for ten seconds after combat and says so in
	// the chat box; a player waits and presses the button again.
	for try := range 5 {
		s.expectInGame = false
		s.click(x, y)
		if s.until(150, func() bool { return !inGame(c) }) {
			s.wait(25)
			s.ok(step, "logged out from %s; back at the title screen (state %d)", at, c.TitleScreenState)
			return true
		}
		s.expectInGame = true
		s.logf("%s try %d: still in game 3 s after the button; chat box: %q", step, try+1, c.MessageText[0])
		s.wait(200)
	}
	s.fail(step, "still in game after pressing the logout button five times in 35 s")
	return false
}

// cheat sends a "::" line; the server runs them when it is in debug mode.
func (s *script) cheat(line string) {
	s.say("::" + line)
	s.wait(40) // more than one server tick
	s.dismiss()
}

// dismiss clicks away a game message shown in place of the chat box (while a
// tutorial interface is open the client shows them there, and takes the next
// click anywhere as "continue").
func (s *script) dismiss() {
	if text, shown := modalMessage(s.c); shown {
		s.logf("message in place of the chat box: %q; clicking to continue", text)
		s.click(chatbox.Min.X+240, chatbox.Min.Y+40)
		s.wait(3)
	}
}

// newCharacter accepts the character design a new account is shown.
func (s *script) newCharacter(step string) {
	c := s.c
	if !s.until(250, func() bool { return mainLayer(c) != -1 }) {
		s.fail(step, "no design interface was opened for the new account")
		return
	}
	s.wait(25)
	s.shot(step)
	id := mainLayer(c)
	x, y, found := s.find(viewport, "Accept")
	if !found {
		s.fail(step, "interface %d has no Accept button; it offers %q", id, s.options(viewport))
		return
	}
	s.click(x, y)
	if !s.until(250, func() bool { return mainLayer(c) == -1 }) {
		s.fail(step, "interface %d stayed open after Accept", id)
		return
	}
	s.ok(step, "design interface %d accepted and closed", id)
}

// walk clicks a tile in the 3D view, then a point of the minimap.
func (s *script) walk(step string) {
	c := s.c
	x0, z0 := s.pos()
	walked := false
	for _, d := range [][2]int{{3, 0}, {0, 3}, {-3, 0}, {0, -3}, {2, 2}, {-2, -2}} {
		sx, sy, onScreen := s.project(c.LocalPlayer.X+d[0]*128, c.LocalPlayer.Z+d[1]*128, 0)
		if !onScreen {
			continue
		}
		if !s.choose(sx, sy, "Walk here") {
			continue
		}
		wantX, wantZ := x0+d[0], z0+d[1]
		if s.until(400, func() bool { x, z := s.pos(); return x == wantX && z == wantZ }) {
			s.ok(step, "clicked the tile %+d,%+d from %d,%d in the 3D view and arrived at %s", d[0], d[1], x0, z0, s.posString())
			walked = true
			break
		}
		s.logf("the click towards %d,%d ended at %s; trying another tile", wantX, wantZ, s.posString())
		x0, z0 = s.pos()
	}
	if !walked {
		s.fail(step, "no click in the 3D view moved the player to the clicked tile")
	}
	s.shot(step)

	x0, z0 = s.pos()
	for _, d := range [][2]int{{18, -12}, {-18, 12}, {12, 18}, {-12, -18}} {
		s.click(minimapCentre.X+d[0], minimapCentre.Y+d[1])
		if s.until(100, func() bool { x, z := s.pos(); return x != x0 || z != z0 }) {
			s.until(500, func() bool { return c.LocalPlayer.PathLength == 0 })
			s.wait(30)
			s.ok(step+"-minimap", "clicked the minimap %+d,%+d px off its centre: walked from %d,%d to %s", d[0], d[1], x0, z0, s.posString())
			return
		}
	}
	s.fail(step+"-minimap", "no minimap click moved the player from %d,%d", x0, z0)
}

// tabs opens every side tab the server has set.
func (s *script) tabs(step string) {
	c := s.c
	var opened []string
	for i, p := range tabCentre {
		if c.TabInterfaceID[i] == -1 {
			continue
		}
		s.click(p.X, p.Y)
		s.wait(8)
		if sideTab(c) != i {
			s.fail(step, "clicked tab %d, the client shows tab %d", i, sideTab(c))
			continue
		}
		opened = append(opened, strconv.Itoa(i)+"="+strconv.Itoa(c.TabInterfaceID[i]))
		s.move(neutral.X, neutral.Y) // off every button: no hover highlight in the frame
		s.wait(4)
		s.shot("tab"+strconv.Itoa(i), sidebar)
	}
	if len(opened) < 10 {
		s.fail(step, "only %d side tabs are set: %v", len(opened), opened)
		return
	}
	s.ok(step, "%d side tabs opened (tab=interface): %s", len(opened), strings.Join(opened, " "))
}

// nearest is the npc of that name closest to the player.
func (s *script) nearest(name string) (npc, bool) {
	c := s.c
	var best npc
	found := false
	dist := func(n npc) int {
		dx, dz := n.x-c.LocalPlayer.X, n.z-c.LocalPlayer.Z
		return dx*dx + dz*dz
	}
	for _, n := range npcs(c) {
		if n.name == name && (!found || dist(n) < dist(best)) {
			best, found = n, true
		}
	}
	return best, found
}

// npcOption picks an option of the nearest npc of that name. When the npc is
// in view but the option is not offered where it stands — a wall or a roof is
// in the way, or it is off the edge of the 3D view — the camera is turned
// with the arrow key, as a player would turn it.
func (s *script) npcOption(name, option string) bool {
	for try := range 40 {
		n, found := s.nearest(name)
		if !found {
			s.wait(25)
			continue
		}
		for _, height := range []int{60, 100, 30} {
			sx, sy, onScreen := s.project(n.e.X, n.e.Z, height)
			if onScreen && s.choose(sx, sy, option+" "+name) {
				return true
			}
		}
		if try%3 == 2 {
			s.step(platform.KeyPress{Key: platform.KeyLeft, Down: true})
			s.wait(20)
			s.step(platform.KeyPress{Key: platform.KeyLeft, Down: false})
			s.wait(10)
			s.logf("%s %s is not offered where the npc is drawn; camera turned to yaw %d", option, name, s.c.OrbitCameraYaw)
		}
	}
	return false
}

// npcOptionUntil picks an option of an npc and waits for its effect, done.
// When there is none after ten seconds it calls again (nil: nothing to do)
// and clicks once more, as a player would. A click on a wandering npc can
// come to nothing without anything being wrong:
//   - the npc steps away between the menu and the click, which then is a
//     "Walk here";
//   - the npc has left the place the client's route leads to, and the
//     server's chase, which goes in a straight line, stands at a wall or a
//     counter until the npc comes back (the reference server's does too);
//   - the server gives the approach up with "I can't reach that!".
//
// Every repeat is logged.
func (s *script) npcOptionUntil(step, name, option string, done func() bool, again func()) bool {
	for try := range 4 {
		if try > 0 && again != nil {
			again()
		}
		if !s.npcOption(name, option) {
			s.fail(step, "could not pick %s on %q; npcs in view: %v", option, name, npcNames(s.c))
			return false
		}
		if s.until(500, done) {
			return true
		}
		s.logf("%s try %d: nothing came of %s %s; chat box: %q", step, try+1, option, name, s.c.MessageText[0])
	}
	s.fail(step, "four clicks on %s %s had no effect", option, name)
	return false
}

// dialogue reads and answers the pages of a conversation: "continue" where it
// is offered, otherwise the first choice.
func (s *script) dialogue(step string) int {
	c := s.c
	pages := 0
	for pages < 20 {
		if !s.until(200, func() bool { return chatLayer(c) != -1 }) {
			break
		}
		s.wait(5)
		id := chatLayer(c)
		texts := layerTexts(id)
		opts := s.options(chatbox)
		if len(opts) == 0 {
			s.logf("%s page %d: interface %d %q offers nothing to click", step, pages+1, id, texts)
			break
		}
		pick := opts[0]
		for _, o := range opts {
			if strings.Contains(strings.ToLower(o), "continue") {
				pick = o
			}
		}
		pages++
		s.logf("%s page %d: interface %d %q -> %q", step, pages, id, texts, pick)
		if pages <= 3 {
			s.shot(step+"-page"+strconv.Itoa(pages), chatbox.Inset(-12))
		}
		x, y, _ := s.find(chatbox, pick)
		s.click(x, y)
		s.until(200, func() bool { return chatLayer(c) != id || !slices.Equal(layerTexts(id), texts) })
	}
	return pages
}

// talk has a conversation with an npc and reads it to its end.
func (s *script) talk(step, name string) {
	c := s.c
	if !s.npcOptionUntil(step, name, "Talk-to", func() bool { return chatLayer(c) != -1 }, nil) {
		return
	}
	pages := s.dialogue(step)
	if pages < 2 {
		s.fail(step, "the conversation with %s had %d page(s)", name, pages)
		return
	}
	if chatLayer(c) != -1 {
		s.fail(step, "the dialogue is still open after %d pages (interface %d)", pages, chatLayer(c))
		return
	}
	s.ok(step, "talked to %s through %d pages; the chat box is back", name, pages)
}

// closeShop checks that a shop is open and closes it.
func (s *script) closeShop(step string) {
	c := s.c
	if !s.until(750, func() bool { return mainLayer(c) != -1 && sideLayer(c) != -1 }) {
		s.fail(step, "no shop opened in 15 s (main %d, side %d)", mainLayer(c), sideLayer(c))
		return
	}
	s.wait(25)
	s.move(neutral.X, neutral.Y)
	s.wait(4)
	s.shot(step)
	main, side := mainLayer(c), sideLayer(c)
	stock := s.options(viewport)
	x, y, found := s.find(viewport, "Close")
	if !found {
		s.fail(step, "the shop interface %d has no Close button; it offers %q", main, stock)
		return
	}
	s.click(x, y)
	if !s.until(250, func() bool { return mainLayer(c) == -1 && sideLayer(c) == -1 }) {
		s.fail(step, "the shop stayed open after Close (main %d, side %d)", mainLayer(c), sideLayer(c))
		return
	}
	s.ok(step, "shop open (interface %d, inventory side interface %d, %d different menu entries on its stock) and closed again", main, side, len(stock))
}

// trade opens a shop with the Trade option of a shopkeeper.
func (s *script) trade(step, name string) {
	if !s.npcOptionUntil(step, name, "Trade", func() bool { return mainLayer(s.c) != -1 }, nil) {
		return
	}
	s.closeShop(step)
}

// chat says a line in public chat and waits for the server to send it back.
func (s *script) chat(step, line string) {
	c := s.c
	s.say(line)
	heard := func() bool {
		return slices.ContainsFunc(c.MessageText[:20], func(m string) bool { return strings.EqualFold(m, line) })
	}
	if !s.until(250, heard) {
		s.fail(step, "said %q; the chat box holds %q", line, c.MessageText[:5])
		return
	}
	s.shot(step)
	s.ok(step, "said %q and received it back from the server (chat box line %q, overhead %q)", line, c.MessageText[0], c.LocalPlayer.Chat)
}

// groundStack reports whether objs lie on the player's tile.
func (s *script) groundStack() bool {
	c := s.c
	return c.LevelObjStacks[c.CurrentLevel][c.LocalPlayer.X>>7][c.LocalPlayer.Z>>7] != nil
}

// dropTake is given an obj, drops it from the inventory and takes it back.
func (s *script) dropTake(step, give, objName string) {
	c := s.c
	s.cheat("give " + give + " 1")
	s.click(tabCentre[tabInventory].X, tabCentre[tabInventory].Y)
	s.wait(10)
	x, y, found := s.find(sidebar, "Drop "+objName)
	if !found {
		s.fail(step, "no %q in the inventory after ::give %s; the side panel offers %q", objName, give, s.options(sidebar))
		return
	}
	s.shot(step+"-held", sidebar)
	if !s.choose(x, y, "Drop "+objName) {
		s.fail(step, "could not pick Drop; menu %q", s.menu())
		return
	}
	if !s.until(250, func() bool { _, _, held := s.find(sidebar, "Drop "+objName); return !held && s.groundStack() }) {
		s.fail(step, "after Drop: obj on the player's tile %v, inventory still offers it %v", s.groundStack(), !s.groundStack())
		return
	}
	s.wait(10)
	s.shot(step + "-dropped")
	s.ok(step+"-drop", "%s left the inventory and lies on the player's tile %s", objName, s.posString())

	taken := false
	for range 5 {
		sx, sy, onScreen := s.project(c.LocalPlayer.X, c.LocalPlayer.Z, 0)
		if onScreen && s.choose(sx, sy, "Take "+objName) {
			taken = true
			break
		}
		s.wait(10)
	}
	if !taken {
		s.fail(step, "could not pick Take %s on the player's tile; menu there %q", objName, s.menu())
		return
	}
	if !s.until(250, func() bool { _, _, held := s.find(sidebar, "Drop "+objName); return held && !s.groundStack() }) {
		s.fail(step, "after Take: obj still on the tile %v", s.groundStack())
		return
	}
	s.ok(step+"-take", "%s taken from the ground, back in the inventory", objName)
}

// fight attacks an npc put next to the player and watches the experience.
func (s *script) fight(step, spawn, name string) {
	c := s.c
	s.cheat("setstat attack 60")
	s.cheat("setstat strength 60")
	s.cheat("npcadd " + spawn)
	xp := func() int {
		total := 0
		for _, v := range c.SkillExperience[:7] {
			total += v
		}
		return total
	}
	before := xp()
	// The rat put here may have wandered off, and the nearest other one is
	// shut in the gatehouse, out of anyone's reach: start over with a new one.
	again := func() {
		s.cheat("tele 0,50,50,22,22")
		s.cheat("npcadd " + spawn)
	}
	if !s.npcOptionUntil(step, name, "Attack", func() bool { return xp() > before }, again) {
		return
	}
	s.shot(step)
	// the npc the player faces is the one it is fighting
	id := c.LocalPlayer.TargetID
	if id < 0 || id >= len(c.NPCs) || c.NPCs[id] == nil {
		s.fail(step, "combat experience %d -> %d, but the player faces no npc (%d)", before, xp(), id)
		return
	}
	target := c.NPCs[id]
	gone := s.until(1500, func() bool {
		return !slices.ContainsFunc(npcs(c), func(n npc) bool { return n.e == target })
	})
	if !gone {
		s.fail(step, "%s still in view 30 s after the first hit", name)
		return
	}
	s.ok(step, "attacked %s: combat experience %d -> %d; it died and left the view", name, before, xp())
}

func npcNames(c *client.Client) []string {
	var names []string
	for _, n := range npcs(c) {
		if !slices.Contains(names, n.name) {
			names = append(names, n.name)
		}
	}
	return names
}

// run is the session.
func (s *script) run(user, pass string) {
	c := s.c
	s.shot("title")
	s.shot("title-box", image.Rect(c.ScreenWidth/2-180, c.ScreenHeight/2-90, c.ScreenWidth/2+180, c.ScreenHeight/2+110))
	s.ok("boot", "the client loaded and shows the title screen (title state %d); last loading message %q", c.TitleScreenState, loadingMessage(c))

	if !s.login("login-new", user, pass) {
		return
	}
	s.newCharacter("design")
	s.shot("first-view")

	// Off tutorial island, as the server's own scenarios do it: the side tabs
	// are only set by the login script once the tutorial is complete.
	s.cheat("setvar tutorial 1000")
	s.cheat("tele 0,50,50,22,22")
	if x, z := s.pos(); x != 3222 || z != 3222 {
		s.fail("cheats", "after ::tele 0,50,50,22,22 the player is at %d,%d", x, z)
	} else {
		s.ok("cheats", "::setvar and ::tele typed into the chat box; the player is at %d,%d", x, z)
	}
	if !s.logout("logout-1") || !s.login("login-2", user, pass) {
		return
	}
	if x, z := s.pos(); x != 3222 || z != 3222 {
		s.fail("login-2", "logged back in at %d,%d, logged out at 3222,3222", x, z)
	}
	s.shot("lumbridge")

	s.tabs("tabs")
	s.walk("walk")
	s.chat("chat", "Hello from the smoke test")

	// The Lumbridge general store. Its keeper's conversation ends, on the
	// first answer, by opening the shop; the assistant is asked to trade.
	s.cheat("tele 0,50,50,14,46")
	s.talk("talk", "Shop keeper")
	s.closeShop("shop-talk")
	s.trade("shop-trade", "Shop assistant")

	s.cheat("tele 0,50,50,22,22")
	s.dropTake("obj", "bronze_axe", "Bronze axe")
	s.fight("fight", "rat", "Rat")

	if !s.logout("logout-2") || !s.login("login-3", user, pass) {
		return
	}
	s.click(tabCentre[tabInventory].X, tabCentre[tabInventory].Y)
	s.wait(10)
	if _, _, held := s.find(sidebar, "Drop Bronze axe"); !held {
		s.fail("login-3", "the Bronze axe is not in the inventory after logging back in; the side panel offers %q", s.options(sidebar))
	} else {
		s.ok("login-3", "the saved inventory came back: the Bronze axe is in it")
	}
	s.shot("last")
	s.logout("logout-3")
}
