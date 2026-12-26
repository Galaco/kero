package protocol

import (
	"bytes"
	"testing"
)

func TestPacketReaderFloat32(t *testing.T) {
	// 1.5 as a little endian IEEE 754 float
	reader := NewPacketReader([]byte{0x00, 0x00, 0xC0, 0x3F})
	v, err := reader.ReadFloat32()
	if err != nil {
		t.Fatal(err)
	}
	if v != 1.5 {
		t.Errorf("got %f, want 1.5", v)
	}
}

func TestPacketWriterFloat32RoundTrip(t *testing.T) {
	for _, want := range []float32{0, 1.5, -2.25, 1234.5678} {
		writer := NewPacketWriter()
		writer.WriteFloat32(want)
		got, err := NewPacketReader(writer.Bytes()).ReadFloat32()
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("wrote %f, read %f", want, got)
		}
	}
}

func TestPacketReaderReadBytesOutOfRange(t *testing.T) {
	reader := NewPacketReader([]byte{1, 2, 3})
	if _, err := reader.ReadBytes(-1); err == nil {
		t.Error("expected an error reading a negative number of bytes")
	}
	if _, err := reader.ReadBytes(4); err == nil {
		t.Error("expected an error reading past the end")
	}
	if b, err := reader.ReadBytes(3); err != nil || !bytes.Equal(b, []byte{1, 2, 3}) {
		t.Errorf("got %v, %v, want [1 2 3]", b, err)
	}
	if reader.HasMore() {
		t.Error("expected the reader to be exhausted")
	}
}

func TestPacketReaderString(t *testing.T) {
	reader := NewPacketReader([]byte("abc\x00de"))
	s, err := reader.ReadString()
	if err != nil || s != "abc" {
		t.Fatalf("got %q, %v, want abc", s, err)
	}
	if _, err := reader.ReadString(); err == nil {
		t.Error("expected an error reading an unterminated string")
	}
}

func TestParseConnectionless(t *testing.T) {
	packet := NewConnectionlessPacket(A2S_INFO, []byte("payload"))
	parsed, err := ParseConnectionless(packet.Serialize())
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Type != A2S_INFO || string(parsed.Data) != "payload" {
		t.Errorf("got %s %q", parsed, parsed.Data)
	}

	// Split packets start with -2 as a long instead of -1
	if _, err := ParseConnectionless([]byte{0xFE, 0xFF, 0xFF, 0xFF, 'I'}); err == nil {
		t.Error("expected an error for a split packet header")
	}
	if _, err := ParseConnectionless([]byte{0xFF, 0xFF, 0xFF, 0xFF}); err == nil {
		t.Error("expected an error for a packet without a type")
	}
}
