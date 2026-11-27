package client

import "testing"

// TestFriendListLoadedRedrawsSidebar: FRIENDLIST_LOADED stores the
// friend-server status and marks the sidebar for repaint
// (Client.java:6919-6925 @2e62978):
//
//	this.friendListStatus = this.in.g1();
//	this.redrawSidebar = true;
//
// The friends tab takes its status line and its list length from that
// status (Client.java:10286, 10309, 10481-10492), and the sidebar is only
// repainted while redrawSidebar is set, so without the flag the old state
// stays on screen until something else repaints the tab. Checked by READING the Java;
// the Go handler is driven through TcpIn.
func TestFriendListLoadedRedrawsSidebar(t *testing.T) {
	c := nullStringsClient("Me")
	c.RedrawSidebar = false
	feedPacket(t, c, SERVERPROT_FRIENDLIST_LOADED, []byte{2})
	if c.FriendListStatus != 2 {
		t.Errorf("FriendListStatus = %d, want 2", c.FriendListStatus)
	}
	if !c.RedrawSidebar {
		t.Error("RedrawSidebar not set; Java sets redrawSidebar = true (Client.java:6922)")
	}
}
