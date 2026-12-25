package hashtable

import (
	"bufio"
	"os"
	"strconv"
	"strings"
	"testing"
)

// TestHashTableJavaRef replays the "ht" lines of
// ../testdata/javaref_struct.txt: put / find on the reference HashTable
// (HashTable.java @32f3062, 8 buckets, keys -16..47 so that the bucket mask
// meets negative keys, nodes re-put under other keys), recorded by RUNNING
// tools/javaref/followup/StructRun.java under JDK 25.
func TestHashTableJavaRef(t *testing.T) {
	f, err := os.Open("../testdata/javaref_struct.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()

	type node struct {
		*Linkable
		id int
	}
	nodes := make([]*node, 40)
	byLink := map[*Linkable]int{}
	for i := range nodes {
		nodes[i] = &node{Linkable: &Linkable{}, id: i}
		byLink[nodes[i].Linkable] = i
	}
	ht := NewHashTable(8)
	num := func(s string) int {
		v, err := strconv.Atoi(s)
		if err != nil {
			t.Fatalf("bad integer %q", s)
		}
		return v
	}

	line, finds := 0, 0
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line++
		in, want, _ := strings.Cut(sc.Text(), " => ")
		fields := strings.Fields(in)
		if fields[0] != "ht" {
			continue
		}
		switch fields[1] {
		case "put":
			ht.Put(int64(num(fields[2])), nodes[num(fields[3])].Linkable)
		case "find":
			got := "-"
			if n := ht.Find(int64(num(fields[2]))); n != nil {
				got = strconv.Itoa(byLink[n])
			}
			finds++
			if got != want {
				t.Fatalf("line %d: %s => %s, Java %s", line, in, got, want)
			}
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	if finds < 150 {
		t.Fatalf("only %d find results replayed", finds)
	}
}
