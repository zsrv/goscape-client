//go:build !js

// Command smoke plays a scripted session with the real client against a live
// game server, with no window: log in as a new character, walk, open the side
// tabs, talk to an npc, open a shop, chat, drop and take an obj, fight, log
// out and in again. See docs/shared/PORTING-LESSONS.md §5 (on main) for how it
// is used.
//
// The client runs unchanged — the same Load, loop, socket and renderer as
// cmd/client. Only the host shell differs: instead of the GLFW backend, a
// platform.Backend (backend.go) that feeds the script's mouse and keyboard
// events to the loop and keeps the frames the client presents. The script
// (script.go, scenario.go) sees the game through the client's state and acts
// only through those events.
//
// Exit status: 0 when every step passed and nothing unexpected happened, 1
// otherwise, 3 when the client's loop stopped turning. A Go panic in the
// client ends the process as it would end cmd/client.
//
//	smoke -world-host 127.0.0.1 -world-port 43594 \
//	      -ondemand-server http://127.0.0.1:8080 -user smoke1 -out frames/
//
// The server must run in debug mode (the script uses its "::" cheats to leave
// the tutorial and to move). The disk cache is created in the working
// directory when no other candidate is writable; start from an empty directory
// to have the client load its cache from the server.
package main

import (
	"flag"
	"fmt"
	"os"
	"runtime/pprof"
	"time"

	"github.com/zsrv/goscape-client/pkg/jagex2/client"
	"github.com/zsrv/goscape-client/pkg/jagex2/client/clientextras"
	"github.com/zsrv/goscape-client/pkg/jagex2/platform"
)

func main() {
	worldHost := flag.String("world-host", "127.0.0.1", "game server host")
	worldPort := flag.Int("world-port", 43594, "game server TCP port")
	ondemand := flag.String("ondemand-server", "http://127.0.0.1:8080", "cache server as http://host:port")
	user := flag.String("user", "smoke", "account name; the account must not exist yet")
	pass := flag.String("pass", "password1", "account password")
	out := flag.String("out", ".", "directory the frames are written to")
	lowMem := flag.Bool("low-mem", false, "run the client in low-memory mode")
	stall := flag.Duration("stall", 60*time.Second, "give up when the client's loop has not turned for this long; loading counts, so allow more for a -race build")
	flag.Parse()

	if err := os.MkdirAll(*out, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "smoke:", err)
		os.Exit(2)
	}

	startClient(*worldHost, *worldPort, *ondemand, *lowMem)

	b := newBackend(window.X, window.Y)
	platform.Active = b
	s := &script{b: b, out: *out, start: time.Now()}

	// A loop that stops turning is a hang: print every goroutine and leave.
	go func() {
		for {
			time.Sleep(time.Second)
			if idle := time.Since(time.Unix(0, b.lastPoll.Load())); idle > *stall {
				fmt.Printf("SMOKE HANG the client loop has not turned for %s; goroutines:\n", idle.Round(time.Second))
				_ = pprof.Lookup("goroutine").WriteTo(os.Stdout, 2)
				os.Exit(3)
			}
		}
	}()

	clientextras.ExitFunc = func(int) {
		status := 0
		if len(s.failed) > 0 || len(s.findings) > 0 {
			status = 1
		}
		fmt.Printf("SMOKE RESULT failed steps: %d, findings: %d, frames presented: %d, loop passes: %d\n",
			len(s.failed), len(s.findings), b.frames, b.polls)
		for _, f := range s.failed {
			fmt.Println("SMOKE RESULT failed:", f)
		}
		for _, f := range s.findings {
			fmt.Println("SMOKE RESULT finding:", f)
		}
		os.Exit(status)
	}

	c := client.NewClient()
	s.c = c
	go func() {
		<-b.resume // the first pass of the loop: Load has finished
		s.run(*user, *pass)
		close(b.yield)
	}()
	c.RunShell()
	clientextras.ExitFunc(0)
}
