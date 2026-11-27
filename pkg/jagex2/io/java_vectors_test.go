package io

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The expected values in this file are the output of the reference classes
// (jagex2/io/Isaac.java, Packet.java, FileStream.java @176a85f), compiled
// unmodified and RUN under JDK 25 by a small driver. Each go*Vectors function
// repeats the driver's calls on the Go port; the test compares line by line.

func compareJavaVectors(t *testing.T, java, got string) {
	t.Helper()
	want := strings.Split(strings.TrimSpace(java), "\n")
	have := strings.Split(strings.TrimSpace(got), "\n")
	if len(have) != len(want) {
		t.Fatalf("driver produced %d lines, Java produced %d", len(have), len(want))
	}
	for i := range want {
		if have[i] != want[i] {
			t.Errorf("line %d:\n  go   %s\n  java %s", i+1, have[i], want[i])
		}
	}
}

// Line formats:
//
//	isaac S      new Isaac(S): outputs 0-5, 254-259 and 997-999 of the first
//	             1000, then acc = fold(acc*31 + v) over all 1000 as a long
//	isaac50 A B  new Isaac(S with 50 added to each word), the login's inbound
//	             cipher (Client.java:2652-2655 @176a85f): first two outputs
//	p1enc HEX    ten pIsaac(i*29) calls with a fresh Isaac(S)
const javaIsaacVectors = `
isaac 0,0,0,0 405143795 806046349 807101986 -1333080799 695195257 -1722677527 -652564680 -412232903 2053665039 1700047834 -1866397865 190727007 -146890788 -1807024892 -1530535841 acc=2653827275047387885
isaac50 -1022711690 1006934210
p1enc f3aa5c78ed7a63ef97f4
isaac 1,2,3,4 -621246914 1957022519 -1345000077 -2021884860 -1882702437 1616913581 -647665475 681500538 1010642953 -660738816 -1435067980 -951602081 -1004833694 1944434194 1841805132 acc=8088267032710951115
isaac50 570203416 2055224943
p1enc 3e54ad9b0f3e5892f041
isaac -1,-2,2147483647,-2147483648 748483375 -768735473 43233743 -269357152 -593503399 1790441913 2081031492 -548770858 -494650315 1214285263 361621783 1377348709 -2135640118 -2145880191 -1206804295 acc=-188506889737536624
isaac50 764673081 1395577718
p1enc 2f2c09f7cd4a6c5da3f6
isaac 99999999,12345678,-559038737,305419896 -1106980850 185752787 1488794604 -1621245272 375963384 1503507472 -1705158777 -1863869025 -1154009433 -972548109 1633575922 58061550 33652813 -1788204637 -652745236 acc=-3468117674275461270
isaac50 564369911 -1964712875
p1enc 0ef026ff6ca13353a453
`

func goIsaacVectors() string {
	var sb strings.Builder
	for _, s := range [][4]int{{0, 0, 0, 0}, {1, 2, 3, 4}, {-1, -2, 0x7FFFFFFF, -0x80000000}, {99999999, 12345678, -559038737, 305419896}} {
		is := NewIsaac(s)
		fmt.Fprintf(&sb, "isaac %d,%d,%d,%d", s[0], s[1], s[2], s[3])
		acc := int64(0)
		for i := range 1000 {
			v := is.TakeNextValue()
			if i < 6 || (i >= 254 && i < 260) || i >= 997 {
				fmt.Fprintf(&sb, " %d", v)
			}
			acc = acc*31 + int64(v)
		}
		fmt.Fprintf(&sb, " acc=%d\n", acc)
		s2 := s
		for i := range s2 {
			s2[i] += 50
		}
		in := NewIsaac(s2)
		fmt.Fprintf(&sb, "isaac50 %d %d\n", in.TakeNextValue(), in.TakeNextValue())
		p := NewPacket(make([]byte, 16))
		p.Random = NewIsaac(s)
		for i := range 10 {
			p.P1Isaac(i * 29)
		}
		fmt.Fprintf(&sb, "p1enc %s\n", hex.EncodeToString(p.Data[:10]))
	}
	return sb.String()
}

func TestIsaacMatchesJavaVectors(t *testing.T) {
	compareJavaVectors(t, javaIsaacVectors, goIsaacVectors())
}

// rsa IN OUT: pdata(IN) then rsaenc with the client's login key; OUT is the
// whole buffer (length byte + BigInteger.toByteArray()). The inputs cover a
// first byte >= 0x80 (BigInteger reads it as negative), zero, and results
// whose byte array is 65 bytes (sign byte prepended) or 63 (leading zero).
const javaRSAVectors = `
rsa 0a 407b5edb020fcebcf9c3b367307e910eb348ff4117607ee4e8a028b40bb7371528485e06bcf5981599188c0c54fab5cf5e03bed3814d6c7fc77a00fa59c18baab0
rsa 0a0000000100000002000000030000000400000005746573740a746573740a 405de0d67230d97d969f705251981f73c97ce5967994c81c595ef394c3162057d181f27eab29bc60b6f29427160530f1d7dc30daffdb600a54b960b6fcbfc0ddcb
rsa 80 4040f1cbca4f14463ccfbac3363b222e892a807f3ea73c3aef4fb11a82d207504025cdf71d3f47f78560af83bfe958031b614e4cca776e1f8490a228e3424cad41
rsa ff 410088c38748a58228f7261cdc340b5691d7d0975dee0ecdb717609e6bf971eb3fe723ef9d130e4686813739768ad9472eb46d8bfcc042c1a5fcb05e931f632eea5c
rsa 00 0100
rsa 7f 4038a9ed436cc7fcbda30c304e1d70716245ad08b89560aafec2fc61f08c8ebe3887a9a09b51a0cd337b7bb87a78d3616f21f24d4fb8f1e1f6ab0ddefd71ed8486
rsa 8000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000 404ae28c62e124cfab29f21c47e554230dc6231f981cf6602a5119c93911cfbf5867804a85d02cbd014f97d979a1b80ae7c0b767c6173ce9ae55f00ea3a891a103
rsa 0a11223344556677 400b53d5f5e7223b2adf349a6bcc4c1512cc90a0a28dd74f810e40d1233b710849d904ecfaa0c5c91ef246fa37fcb8927b70c482ba28f5a5fcf4f4e78c6b1de740
rsa 0a00034d 410088ab65fead4eaf4f3ee350d8a1a45959b039654d61d15c4d76e54ec0eccb591876469649a2a1b6534761583d0cfd6b6990ae992bde02d0f96f9edcabe671b1b9
rsa 0a00144d 4100881986f6d15f72a30df4efe763315e9d5caeba6e016479e25c775c1ef53efd8c1ba4e4fa6c1d189e774dcde563151f86af2c61349df959a26482308df82072e2
rsa 0a01064d 3f13935568aa19b56c925e8c23fb14841d7dc248ebbd422585b4980ad62efad6711c8cafa2deb0bf2c5d42753c4983b91714a8681eb646d8c21c2605e6889d83
rsa 0a012c4d 3f03bc4f267d3266186bca8d9150e2bfbfb0c40eaeb0c805c97a824741fc328de8a4cf597d63c9bda1636a1b0a2f5674221e72b5146a4eac54ff2490e288606c
`

func goRSAVectors() string {
	var sb strings.Builder
	n, _ := new(big.Int).SetString("7162900525229798032761816791230527296329313291232324290237849263501208207972894053929065636522363163621000728841182238772712427862772219676577293600221789", 10)
	e, _ := new(big.Int).SetString("58778699976184461502525193738213253649000149147835990136706041084440742975821", 10)
	for _, in := range []string{
		"0a", "0a0000000100000002000000030000000400000005746573740a746573740a", "80", "ff", "00", "7f",
		"8000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000",
		"0a11223344556677", "0a00034d", "0a00144d", "0a01064d", "0a012c4d",
	} {
		b, _ := hex.DecodeString(in)
		p := NewPacket(make([]byte, 200))
		p.PData(b, len(b), 0)
		p.RSAEnc(n, e)
		fmt.Fprintf(&sb, "rsa %s %s\n", in, hex.EncodeToString(p.Data[:p.Pos]))
	}
	return sb.String()
}

func TestRSAEncMatchesJavaVectors(t *testing.T) {
	compareJavaVectors(t, javaRSAVectors, goRSAVectors())
}

// Two FileStreams (archives 1 and 2) share one dat file, as the client's do.
//
//	fsw S F LEN OK datlen=N  stream S write(file F, LEN bytes): result, dat length after
//	fsr S F LEN SHA | null   stream S read(file F)
//	fsfile NAME LEN SHA      the three files at the end
//
// The script covers a missing file, block-boundary sizes (512, 513, 1024,
// 1025), overwriting in place with a shorter and a longer file, an empty
// file, a file over maxFileSize (written, but unreadable) and two archives
// using the same file id.
const javaFileStreamVectors = `
fsr 0 0 null
fsw 0 0 1 true datlen=529
fsw 0 1 512 true datlen=1560
fsw 0 2 513 true datlen=2089
fsw 1 1 1500 true datlen=4124
fsr 0 1 512 891dfe5961792255ff45c4adb3436fcbeb3b9e9d531e3aef0cc088acef535d08
fsr 1 1 1500 6b603e925a4168343ac3de46e6f6f285bdaab9c83b1b9d41df3047bbeb63da4b
fsw 0 2 100 true datlen=4124
fsr 0 2 100 480bca5adb8daafe94db684a999e25c5216d4034fe0c5396930d7e5e4e913a01
fsw 0 2 2000 true datlen=5672
fsr 0 2 2000 fd92be5c095f5e659857d1a56d0d1aed75dd3c7fe6cd810865cf06341d5a5cfb
fsw 1 7 0 true datlen=5672
fsr 1 7 null
fsr 1 6 null
fsw 0 9 1024 true datlen=6760
fsw 1 1 600 true datlen=6760
fsr 1 1 600 fb27d5fc1e6f38e44cc0742d47b0bf690cbacc1d66810abb5fbb69272d8a7e7e
fsr 0 9 1024 2bdb11de99b454afbc55d967b280bd600e737722670b6e30ea14e1b41d84fe86
fsw 0 0 1025 true datlen=7289
fsr 0 0 1025 142d6c465172670ce85252a740ebb05f6e3d07aa275f3eba5a3ef25af60dba44
fsw 1 3 500001 true datlen=515617
fsr 1 3 null
fsr 0 5 null
fsw 0 5 3000 true datlen=518888
fsw 0 5 2500 true datlen=518888
fsr 0 5 2500 b0b79e2c50b2c9691bc7f3f8ad4e8f4c0caee48e7978d269f851eea7e417d287
fsw 1 0 511 true datlen=519479
fsr 1 0 511 dd72be36339c29441a15df9d600969e00d194ac6ba6d685d866121ca893fbaea
fsr 0 3 null
fsfile main_file_cache.dat 519479 e90c5c5c126632be31a5aca88cbb1bc0e109bab8d2bac9d371b8d0113f239188
fsfile main_file_cache.idx0 60 e7499ae075d418b4140689c3fd67e9219804719dd077ea72bcd9a8a368e24380
fsfile main_file_cache.idx1 48 b266f7fe396ca801e9d8e34e44f7fb0c221f3841c65ccc35f4183de375783325
`

func goFileStreamVectors(dir string) string {
	var sb strings.Builder
	open := func(name string) *os.File {
		f, err := os.OpenFile(filepath.Join(dir, name), os.O_RDWR|os.O_CREATE, 0o644)
		if err != nil {
			panic(err)
		}
		return f
	}
	dat, i0, i1 := open("main_file_cache.dat"), open("main_file_cache.idx0"), open("main_file_cache.idx1")
	streams := [2]*FileStream{NewFileStream(dat, i0, 1, 500000), NewFileStream(dat, i1, 2, 500000)}
	pattern := func(n, seed int) []byte {
		b := make([]byte, n)
		x := int32(seed)
		for i := range b {
			x = x*1103515245 + 12345
			b[i] = byte(x >> 16)
		}
		return b
	}
	// {stream, 0 write / 1 read, file, length, seed}
	ops := [][5]int{
		{0, 1, 0, 0, 0}, {0, 0, 0, 1, 1}, {0, 0, 1, 512, 2}, {0, 0, 2, 513, 3}, {1, 0, 1, 1500, 4}, {0, 1, 1, 0, 0}, {1, 1, 1, 0, 0},
		{0, 0, 2, 100, 5}, {0, 1, 2, 0, 0}, {0, 0, 2, 2000, 6}, {0, 1, 2, 0, 0}, {1, 0, 7, 0, 7}, {1, 1, 7, 0, 0}, {1, 1, 6, 0, 0},
		{0, 0, 9, 1024, 8}, {1, 0, 1, 600, 9}, {1, 1, 1, 0, 0}, {0, 1, 9, 0, 0}, {0, 0, 0, 1025, 10}, {0, 1, 0, 0, 0}, {1, 0, 3, 500001, 11}, {1, 1, 3, 0, 0},
		{0, 1, 5, 0, 0}, {0, 0, 5, 3000, 12}, {0, 0, 5, 2500, 13}, {0, 1, 5, 0, 0}, {1, 0, 0, 511, 14}, {1, 1, 0, 0, 0}, {0, 1, 3, 0, 0},
	}
	for _, op := range ops {
		s := streams[op[0]]
		if op[1] == 0 {
			d := pattern(op[3], op[4])
			ok := s.WriteToFile(len(d), op[2], d)
			fi, _ := dat.Stat()
			fmt.Fprintf(&sb, "fsw %d %d %d %t datlen=%d\n", op[0], op[2], op[3], ok, fi.Size())
		} else if d := s.ReadFromFile(op[2]); d == nil {
			fmt.Fprintf(&sb, "fsr %d %d null\n", op[0], op[2])
		} else {
			sum := sha256.Sum256(d)
			fmt.Fprintf(&sb, "fsr %d %d %d %s\n", op[0], op[2], len(d), hex.EncodeToString(sum[:]))
		}
	}
	for _, f := range []*os.File{dat, i0, i1} {
		_ = f.Close()
	}
	for _, name := range []string{"main_file_cache.dat", "main_file_cache.idx0", "main_file_cache.idx1"} {
		d, _ := os.ReadFile(filepath.Join(dir, name))
		sum := sha256.Sum256(d)
		fmt.Fprintf(&sb, "fsfile %s %d %s\n", name, len(d), hex.EncodeToString(sum[:]))
	}
	return sb.String()
}

// TestFileStreamMatchesJavaVectors: the same script leaves byte-identical dat
// and idx files and returns the same data at every step. Java and Go were
// also run over the packed 245.2 cache (every file of all five indexes): identical.
func TestFileStreamMatchesJavaVectors(t *testing.T) {
	compareJavaVectors(t, javaFileStreamVectors, goFileStreamVectors(t.TempDir()))
}
