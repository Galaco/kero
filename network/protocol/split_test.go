package protocol

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"hash/crc32"
	"strings"
	"testing"
)

// rulesPacket is a whole A2S_RULES response with two rules
func rulesPacket() []byte {
	w := NewPacketWriter()
	w.WriteUint16(2)
	w.WriteString("sv_gravity")
	w.WriteString("800")
	w.WriteString("mp_timelimit")
	w.WriteString("30")
	return NewConnectionlessPacket(S2A_RULES, w.Bytes()).Serialize()
}

// compressedRules is rulesPacket compressed by bzip2 (Python's bz2.compress at level 9)
const compressedRules = "425a6839314159265359e41e1e010000134f80d000484002000000a2a65d200000a000229a68d3d400f485309a680d313a5e944095022fe275a2add30b4cc9423bdcc5be2ee48a70a121c83c3c02"

// splitDatagram builds one datagram of a split response. extra goes between the header and the payload.
func splitDatagram(id int32, total, number byte, withSize bool, extra, payload []byte) []byte {
	var b bytes.Buffer
	b.Write(SplitHeader)
	binary.Write(&b, binary.LittleEndian, id)
	b.WriteByte(total)
	b.WriteByte(number)
	if withSize {
		binary.Write(&b, binary.LittleEndian, uint16(1248))
	}
	b.Write(extra)
	b.Write(payload)
	return b.Bytes()
}

// split splits payload into datagrams of at most size bytes of payload
func split(id int32, payload []byte, size int, withSize bool) [][]byte {
	var chunks [][]byte
	for len(payload) > size {
		chunks = append(chunks, payload[:size])
		payload = payload[size:]
	}
	chunks = append(chunks, payload)
	datagrams := make([][]byte, len(chunks))
	for i, chunk := range chunks {
		datagrams[i] = splitDatagram(id, byte(len(chunks)), byte(i), withSize, nil, chunk)
	}
	return datagrams
}

func reassemble(t *testing.T, datagrams ...[]byte) ([]byte, error) {
	t.Helper()
	var response SplitResponse
	for i, datagram := range datagrams {
		complete, err := response.Add(datagram)
		if err != nil {
			t.Fatalf("datagram %d: %v", i, err)
		}
		if complete != (i == len(datagrams)-1) {
			t.Fatalf("datagram %d of %d: got complete %v", i, len(datagrams), complete)
		}
	}
	return response.Payload()
}

func TestSplitResponse(t *testing.T) {
	want := rulesPacket()
	for _, withSize := range []bool{true, false} {
		datagrams := split(1234, want, 10, withSize)
		if len(datagrams) != 4 {
			t.Fatalf("got %d datagrams, want 4", len(datagrams))
		}
		orders := map[string][][]byte{
			"in order":     datagrams,
			"out of order": {datagrams[2], datagrams[0], datagrams[3], datagrams[1]},
		}
		for name, order := range orders {
			got, err := reassemble(t, order...)
			if err != nil || !bytes.Equal(got, want) {
				t.Errorf("%s, with size %v: got % X, %v, want % X", name, withSize, got, err, want)
			}
		}
	}
}

func TestSplitResponseOfOneDatagram(t *testing.T) {
	got, err := reassemble(t, split(1, rulesPacket(), 1000, true)...)
	if err != nil || !bytes.Equal(got, rulesPacket()) {
		t.Errorf("got % X, %v", got, err)
	}
}

func TestSplitResponseIgnoresRepeatsAndOtherResponses(t *testing.T) {
	datagrams := split(7, rulesPacket(), 20, true)
	other := split(8, []byte("\xFF\xFF\xFF\xFFEother response"), 20, true)

	var response SplitResponse
	for _, datagram := range [][]byte{datagrams[0], other[0], datagrams[0]} {
		if complete, err := response.Add(datagram); complete || err != nil {
			t.Fatalf("got complete %v, %v", complete, err)
		}
	}
	if complete, err := response.Add(datagrams[1]); !complete || err != nil {
		t.Fatalf("got complete %v, %v", complete, err)
	}
	if got, err := response.Payload(); err != nil || !bytes.Equal(got, rulesPacket()) {
		t.Errorf("got % X, %v", got, err)
	}
}

func TestSplitResponseRejectsMalformedDatagrams(t *testing.T) {
	cases := map[string][]byte{
		"not split":         append([]byte{0xFF, 0xFF, 0xFF, 0xFF}, make([]byte, 8)...),
		"short header":      {0xFE, 0xFF, 0xFF, 0xFF, 1, 0, 0, 0, 2},
		"no datagrams":      splitDatagram(1, 0, 0, true, nil, nil),
		"number past total": splitDatagram(1, 2, 2, true, nil, nil),
	}
	for name, datagram := range cases {
		var response SplitResponse
		if _, err := response.Add(datagram); err == nil {
			t.Errorf("%s: got no error", name)
		}
	}

	var response SplitResponse
	response.Add(splitDatagram(1, 2, 0, true, nil, []byte{0xFF, 0xFF, 0xFF, 0xFF, 'E'}))
	if _, err := response.Add(splitDatagram(1, 3, 1, true, nil, nil)); err == nil {
		t.Error("got no error for a datagram that changes the number of datagrams")
	}
	if _, err := response.Payload(); err == nil || !strings.Contains(err.Error(), "incomplete") {
		t.Errorf("got %v for an incomplete response, want it reported incomplete", err)
	}
}

func TestSplitResponseRejectsUnrecognisedHeader(t *testing.T) {
	_, err := reassemble(t, splitDatagram(1, 1, 0, true, nil, []byte("not a connectionless packet")))
	if err == nil || !strings.Contains(err.Error(), "unrecognised header") {
		t.Errorf("got %v", err)
	}
}

// compressedDatagrams splits the compressed rules, as servers before the Orange Box did, without the size field.
// The first datagram has the decompressed size and checksum.
func compressedDatagrams(t *testing.T, size, checksum uint32) [][]byte {
	t.Helper()
	compressed, err := hex.DecodeString(compressedRules)
	if err != nil {
		t.Fatal(err)
	}
	const id = -0x7FFFFFF0 // the top bit marks the response compressed
	extra := binary.LittleEndian.AppendUint32(binary.LittleEndian.AppendUint32(nil, size), checksum)
	return [][]byte{
		splitDatagram(id, 2, 0, false, extra, compressed[:40]),
		splitDatagram(id, 2, 1, false, nil, compressed[40:]),
	}
}

func TestCompressedSplitResponse(t *testing.T) {
	want := rulesPacket()
	got, err := reassemble(t, compressedDatagrams(t, uint32(len(want)), crc32.ChecksumIEEE(want))...)
	if err != nil || !bytes.Equal(got, want) {
		t.Errorf("got % X, %v, want % X", got, err, want)
	}
}

func TestCompressedSplitResponseIsChecked(t *testing.T) {
	want := rulesPacket()
	cases := map[string]struct {
		size, checksum uint32
		want           string
	}{
		"wrong checksum": {uint32(len(want)), crc32.ChecksumIEEE(want) + 1, "CRC32"},
		"too short":      {uint32(len(want)) - 1, crc32.ChecksumIEEE(want), "decompressed to 38 bytes, want 37"},
		"too long":       {uint32(len(want)) + 1, crc32.ChecksumIEEE(want), "decompressed to 38 bytes, want 39"},
		"enormous":       {1 << 31, 0, "more than"},
	}
	for name, c := range cases {
		_, err := reassemble(t, compressedDatagrams(t, c.size, c.checksum)...)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got %v, want an error containing %q", name, err, c.want)
		}
	}
}
