package io

// Java: Protocol.CLIENTPROT_SCRAMBLE (jagex2/io/Protocol.java:9 @6834c72), a
// 257-entry opcode table, is not ported: nothing in the Java client reads it
// (Client.java:114 copies the reference into a field that nothing reads
// either). It is what the deobfuscation left of the opcode scrambling.

// Java: Protocol.SERVERPROT_SIZE (jagex2/io/Protocol.java:12 @6834c72).
// vs 274: the same messages with the same lengths under new numbers, and one
// more, SOUND_AREA (91), of length 4. As before one entry (122, length 6) has
// no message in the client. Copied by machine from the Java source; never
// patch it entry by entry, the numbers move with every revision.
var SERVERPROT_SIZES = []int{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 2, 3, 0, 0, 0, 0, 6, 0, 0, -1, 0, 0, 0, 0, 0, 0, 2, 4, 2, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 2, -2, 0, 0, 0, 0, 0, 0, 0, 4, 0, 0, 0, -2, 5, 0, 0, 3, 0, -2, 0, 0, 0, 0, 0, 3, 0, 6, 0, 3, -2, 0, 0, 6, 0, 2, 6, 14, 0, 0, 0, 15, 0, 0, 4, 4, 0, 0, 0, 0, 0, 6, 0, 0, 0, 0, 0, 0, 0, 0, 4, -2, 0, 0, 0, 0, -2, 0, 0, 6, 0, 7, 0, 2, 3, 0, 6, 0, 0, 0, 0, 2, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 3, 0, 0, 0, 0, 0, 2, 0, 0, 0, 0, 0, 0, 0, 0, 0, 6, 2, 0, 0, 0, 0, 4, 0, 0, 0, 0, 0, 0, 0, 9, 0, 0, 0, 0, 0, 0, 0, 7, 5, 0, 0, 0, 1, 0, 0, 4, 0, 0, 2, -2, 1, 0, 0, 0, 0, 2, 1, -1, 0, 0, 0, 0, 0, 0, 0, 2, 0, 0, 0, 4, 0, 0, 4, 0, 0, 0, 0, 0, 0, 0, 4, 0, 0, 4, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 6, 0, 1, 0, 0, 0, 0, 0, 0, 0, -1, 4, 0, 0, 1, 0, 0, 0, 0, 2, 10, 0, 0, 0}
