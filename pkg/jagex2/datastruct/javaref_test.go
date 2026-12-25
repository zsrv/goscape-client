package datastruct

import (
	"bufio"
	"os"
	"strconv"
	"strings"
	"testing"
)

// TestStructJavaRef replays testdata/javaref_struct.txt: 3000 generated
// operations on the reference LinkList, DoublyLinkList and LruCache
// (jagex2/datastruct @2e62978), recorded with their results by RUNNING
// tools/javaref/followup/StructRun.java under JDK 25. The twenty list nodes
// sit in the LinkList and the DoublyLinkList at once, as OnDemandRequest does. The
// LruCache is driven the way all its callers drive it — find, and put on a
// miss — which is the contract the map-based Go LruCache documents. (The
// "ht" lines are replayed by the hashtable package's test.)
func TestStructJavaRef(t *testing.T) {
	f, err := os.Open("testdata/javaref_struct.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()

	nodes := make([]*DoublyLinkable[int], 20)
	for i := range nodes {
		nodes[i] = NewDoublyLinkable(i)
	}
	ll := NewLinkList[int]()
	l2 := NewDoublyLinkList[int]()
	lru := NewLruCache[*int](6)
	id := func(n *Linkable[int]) string {
		if n == nil {
			return "-"
		}
		return strconv.Itoa(n.Value)
	}
	num := func(s string) int {
		v, err := strconv.Atoi(s)
		if err != nil {
			t.Fatalf("bad integer %q", s)
		}
		return v
	}

	line, checked := 0, 0
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line++
		in, want, hasResult := strings.Cut(sc.Text(), " => ")
		fields := strings.Fields(in)
		var got string
		switch fields[0] + " " + fields[1] {
		case "ll push":
			ll.AddTail(nodes[num(fields[2])].Linkable)
		case "ll pushfront":
			ll.AddHead(nodes[num(fields[2])].Linkable)
		case "ll popfront":
			got = id(ll.RemoveHead())
		case "ll unlink":
			nodes[num(fields[2])].Unlink()
		case "ll iter":
			var sb strings.Builder
			for n := ll.Head(); n != nil; n = ll.Next() {
				sb.WriteString(id(n) + ",")
			}
			got = sb.String()
		case "ll riter":
			var sb strings.Builder
			for n := ll.Tail(); n != nil; n = ll.Prev() {
				sb.WriteString(id(n) + ",")
			}
			got = sb.String()
		case "ll clear":
			ll.Clear()
		case "l2 push":
			l2.Push(nodes[num(fields[2])])
		case "l2 popfront":
			if n := l2.Pop(); n != nil {
				got = id(n.Linkable)
			} else {
				got = "-"
			}
		case "l2 unlink2":
			nodes[num(fields[2])].Uncache()
		case "l2 iter":
			var sb strings.Builder
			for n := l2.Head(); n != nil; n = l2.Next() {
				sb.WriteString(id(n.Linkable) + ",")
			}
			got = sb.String()
		case "l2 size":
			got = strconv.Itoa(l2.Size())
		case "lru get":
			key := int64(num(fields[2]))
			if hit := lru.Get(key); hit != nil {
				got = "hit " + strconv.Itoa(*hit)
			} else {
				// Java: "miss <n>" — the harness numbers the values it puts.
				n := num(strings.Fields(want)[1])
				lru.Put(key, new(n))
				got = "miss " + strconv.Itoa(n)
			}
		case "lru clear":
			lru.Clear()
		case "ht put", "ht find":
			continue
		default:
			t.Fatalf("line %d: unknown operation %q", line, in)
		}
		if hasResult {
			checked++
			if got != strings.TrimRight(want, " ") && got != want {
				t.Fatalf("line %d: %s => %q, Java %q", line, in, got, want)
			}
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	if line != 3000 || checked < 900 {
		t.Fatalf("replayed %d lines, checked %d results; want 3000 lines", line, checked)
	}
}
