package hashtable

import (
	"bufio"
	"os"
	"strconv"
	"strings"
	"testing"
)

// TestHashTableJavaRef replays the "ht" lines of ../testdata/javaref_struct.txt:
// put and get on the reference HashTable (HashTable.java @cc3781d) with 8
// buckets (the bucket mask meets negative keys, nodes are re-put under other
// keys), recorded by RUNNING tools/javaref/followup/StructRun.java under
// JDK 25.
func TestHashTableJavaRef(t *testing.T) {
	f, err := os.Open("../testdata/javaref_struct.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()

	nodes := make([]*Linkable, 40)
	byLink := map[*Linkable]int{}
	for i := range nodes {
		nodes[i] = &Linkable{}
		byLink[nodes[i]] = i
	}
	ht := NewHashTable(8)
	num := func(s string) int {
		v, err := strconv.Atoi(s)
		if err != nil {
			t.Fatalf("bad integer %q", s)
		}
		return v
	}

	line, gets := 0, 0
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
			ht.Put(int64(num(fields[2])), nodes[num(fields[3])])
		case "get":
			got := "-"
			if n := ht.Get(int64(num(fields[2]))); n != nil {
				got = strconv.Itoa(byLink[n])
			}
			gets++
			if got != want {
				t.Fatalf("line %d: %s => %s, Java %s", line, in, got, want)
			}
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	if gets < 150 {
		t.Fatalf("only %d get results replayed", gets)
	}
}
