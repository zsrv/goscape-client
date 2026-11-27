package io

import (
	"encoding/hex"
	"fmt"
	"math/big"
	"strings"
	"testing"
)

// The expected values in this file are the output of the reference classes
// (jagex2/io/Isaac.java, Packet.java @cc3781d), compiled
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
//	             cipher (deob/client.java:6815-6818): first two outputs
//	p1enc HEX    ten p1isaac(i*29) calls with a fresh Isaac(S)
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
