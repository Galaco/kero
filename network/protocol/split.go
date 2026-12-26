package protocol

import (
	"bytes"
	"compress/bzip2"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
)

// SplitHeader starts each datagram of a response that is too large for one datagram
var SplitHeader = []byte{0xFE, 0xFF, 0xFF, 0xFF}

// maxDecompressedSize limits the size a compressed split response may claim, so a hostile server cannot make the
// client allocate without bound
const maxDecompressedSize = 4 << 20

// IsSplit checks if raw packet data is one datagram of a split response
func IsSplit(data []byte) bool {
	return len(data) >= len(SplitHeader) && bytes.Equal(data[:len(SplitHeader)], SplitHeader)
}

// SplitResponse reassembles a response a server split across several datagrams, in the Source engine's format:
//
//	int32  -2 (SplitHeader)
//	int32  response id; its top bit is set if the response is bzip2 compressed
//	byte   total number of datagrams
//	byte   number of this datagram, from 0
//	uint16 maximum datagram size (absent in some games older than the Orange Box)
//	the first datagram of a compressed response then has:
//	  int32 size of the decompressed response
//	  int32 CRC32 of the decompressed response
//	payload
//
// Datagrams may arrive in any order. The reassembled response is a whole connectionless packet.
type SplitResponse struct {
	id       int32
	parts    [][]byte // datagrams by number, as received
	received int
}

// Add adds a datagram of the response, and reports whether every datagram has now been received. Datagrams of
// another response are ignored, as are repeats.
func (s *SplitResponse) Add(datagram []byte) (complete bool, err error) {
	if !IsSplit(datagram) {
		return false, errors.New("not part of a split response")
	}
	if len(datagram) < 10 {
		return false, errors.New("split response datagram too short for its header")
	}
	id := int32(binary.LittleEndian.Uint32(datagram[4:8]))
	total, number := int(datagram[8]), int(datagram[9])
	if total == 0 {
		return false, errors.New("split response of 0 datagrams")
	}
	if number >= total {
		return false, fmt.Errorf("split response datagram %d of %d", number, total)
	}

	if s.parts == nil {
		s.id = id
		s.parts = make([][]byte, total)
	}
	if id != s.id {
		return s.Complete(), nil
	}
	if total != len(s.parts) {
		return false, fmt.Errorf("split response of %d datagrams has a datagram that says %d", len(s.parts), total)
	}
	if s.parts[number] == nil {
		s.parts[number] = append([]byte(nil), datagram...)
		s.received++
	}
	return s.Complete(), nil
}

// Complete reports whether every datagram of the response has been received
func (s *SplitResponse) Complete() bool {
	return s.parts != nil && s.received == len(s.parts)
}

// Compressed reports whether the response is bzip2 compressed
func (s *SplitResponse) Compressed() bool {
	return s.id < 0
}

// Payload returns the reassembled response, once it is complete
func (s *SplitResponse) Payload() ([]byte, error) {
	if !s.Complete() {
		return nil, errors.New("split response is incomplete")
	}

	headerSize, err := s.headerSize()
	if err != nil {
		return nil, err
	}
	extra := 0
	if s.Compressed() {
		extra = 8
	}

	var payload []byte
	for number, part := range s.parts {
		start := headerSize
		if number == 0 {
			start += extra
		}
		if len(part) < start {
			return nil, fmt.Errorf("split response datagram %d too short for its header", number)
		}
		payload = append(payload, part[start:]...)
	}

	if !s.Compressed() {
		return payload, nil
	}
	first := s.parts[0][headerSize:]
	size := binary.LittleEndian.Uint32(first[0:4])
	checksum := binary.LittleEndian.Uint32(first[4:8])
	if size > maxDecompressedSize {
		return nil, fmt.Errorf("compressed split response claims %d bytes, more than %d", size, maxDecompressedSize)
	}
	decompressed, err := io.ReadAll(io.LimitReader(bzip2.NewReader(bytes.NewReader(payload)), int64(size)+1))
	if err != nil {
		return nil, fmt.Errorf("decompressing split response: %w", err)
	}
	if len(decompressed) != int(size) {
		return nil, fmt.Errorf("compressed split response decompressed to %d bytes, want %d", len(decompressed), size)
	}
	if crc := crc32.ChecksumIEEE(decompressed); crc != checksum {
		return nil, fmt.Errorf("compressed split response has CRC32 %08X, want %08X", crc, checksum)
	}
	return decompressed, nil
}

// headerSize is the size of each datagram's header, with or without the maximum size field. It is told from the
// first datagram, whose payload starts with the connectionless header, or bzip2's signature if compressed.
func (s *SplitResponse) headerSize() (int, error) {
	first := s.parts[0]
	for _, size := range []int{12, 10} {
		if s.Compressed() {
			if start := size + 8; len(first) >= start+3 && string(first[start:start+3]) == "BZh" {
				return size, nil
			}
		} else if len(first) >= size+4 && bytes.Equal(first[size:size+4], ConnectionlessHeader) {
			return size, nil
		}
	}
	return 0, errors.New("split response has an unrecognised header")
}
