//go:build !js

package main

import (
	"fmt"
	"image"
	"strconv"

	"github.com/zsrv/goscape-client/pkg/jagex2/client"
	"github.com/zsrv/goscape-client/pkg/jagex2/client/clientextras"
	"github.com/zsrv/goscape-client/pkg/jagex2/client/sign/signlink"
	"github.com/zsrv/goscape-client/pkg/jagex2/config/component"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/entity"
	"github.com/zsrv/goscape-client/pkg/jagex2/sound/audio"
)

// This file is everything in the driver that differs between the revision
// branches: the startup, the window's layout and the names of the client's
// fields. The other files are the same on every branch.

// startClient is the startup of launch.Run without its platform.Main; keep
// the two in step.
func startClient(worldHost string, worldPort int, ondemandURL string, lowMem bool) {
	fmt.Println("RS2 user client - release #" + strconv.Itoa(244))
	signlink.StoreID = 32
	client.NodeID = 10
	if lowMem {
		client.SetLowMem()
	} else {
		client.SetHighMem()
	}
	client.MembersWorld = true
	clientextras.Host = worldHost
	clientextras.Transport = clientextras.TransportTCP
	clientextras.WorldPort = worldPort
	clientextras.OndemandBaseURL = ondemandURL
	signlink.ConfigureTransport()
	go signlink.StartPriv()
	go func() {
		if client.LowMemory {
			audio.DisableForLowMemory()
			return
		}
		audio.Start()
	}()
}

// The game window and its fixed areas (launch.Run; HandleInput,
// HandleTabInput, MinimapLoop).
var (
	window   = image.Pt(765, 503)
	viewport = image.Rect(4, 4, 516, 338)
	sidebar  = image.Rect(553, 205, 743, 466)
	chatbox  = image.Rect(17, 357, 426, 453)

	// tabCentre is the middle of each side tab's click area.
	tabCentre = [14]image.Point{
		{556, 187}, {584, 186}, {612, 186}, {647, 185}, {681, 186}, {709, 186}, {739, 187},
		{557, 484}, {587, 484}, {614, 484}, {649, 484}, {684, 484}, {711, 484}, {741, 484},
	}
	minimapCentre = image.Pt(550+25+73, 4+5+75)
	// neutral is a point of the window frame with nothing to hover.
	neutral = image.Pt(520, 345)
)

// loadingMessage is the last line of the loading screen; this revision's
// client does not keep it.
func loadingMessage(*client.Client) string { return "" }

func inGame(c *client.Client) bool    { return c.InGame }
func connection(c *client.Client) any { return c.Stream }

// The three places an interface can be open: over the 3D view, in place of
// the side tab, in place of the chat box. -1 when there is none.
func mainLayer(c *client.Client) int { return c.ViewportInterfaceID }
func sideLayer(c *client.Client) int { return c.SidebarInterfaceID }
func chatLayer(c *client.Client) int { return c.ChatInterfaceID }

func sideTab(c *client.Client) int { return c.SelectedTab }

// modalMessage is the game message the client shows in place of the chat box
// while a tutorial interface is open; the next click dismisses it.
func modalMessage(c *client.Client) (string, bool) { return c.ModalMessage, c.ModalMessageSet }

// peek runs fn. (From 254 on the client samples the mouse position from a
// goroutine of its own, which the driver holds off here; this revision has
// no such sampler.)
func peek(_ *client.Client, fn func()) { fn() }

// npc is what the script needs of an npc in view.
type npc struct {
	name string
	x, z int // scene position in 1/128 tile
	e    *entity.ClientNpc
}

func npcs(c *client.Client) []npc {
	var all []npc
	for i := range c.NPCCount {
		e := c.NPCs[c.NPCIDs[i]]
		if e == nil || e.Type == nil {
			continue
		}
		all = append(all, npc{name: e.Type.Name, x: e.X, z: e.Z, e: e})
	}
	return all
}

// layerTexts collects the text of every component below an interface.
func layerTexts(id int) []string {
	var out []string
	var walk func(id int, depth int)
	walk = func(id int, depth int) {
		if id < 0 || id >= len(component.Instances) || component.Instances[id] == nil || depth > 8 {
			return
		}
		com := component.Instances[id]
		if com.Text != "" {
			out = append(out, com.Text)
		}
		for _, child := range com.ChildID {
			walk(child, depth+1)
		}
	}
	walk(id, 0)
	return out
}
