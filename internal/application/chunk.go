package application

import (
	"bytes"
	"crypto/md5"
	"encoding/binary"
	"errors"
)

// Chunk represents a file chunk with header metadata
type Chunk struct {
	SequenceNum uint32
	TotalChunks uint32
	ChunkSize   uint32
	Data        []byte
	Checksum    [16]byte // MD5 checksum
	Timestamp   int64
}

// Encode serializes the Chunk, including header and data, into bytes
func (c *Chunk) Encode() []byte {
	buf := &bytes.Buffer{}

	// Magic number (4 bytes) marking start of packet
	binary.Write(buf, binary.BigEndian, uint32(0xDEADBEEF))

	// Header fields
	binary.Write(buf, binary.BigEndian, c.SequenceNum)
	binary.Write(buf, binary.BigEndian, c.TotalChunks)
	binary.Write(buf, binary.BigEndian, c.ChunkSize)
	buf.Write(c.Checksum[:])
	binary.Write(buf, binary.BigEndian, uint64(c.Timestamp))
	// Reserved 8 bytes for padding/alignment
	buf.Write(make([]byte, 8))

	// Data bytes
	buf.Write(c.Data)

	return buf.Bytes()
}

// DecodeChunk parses bytes into a Chunk struct
func DecodeChunk(data []byte) (*Chunk, error) {
	const headerSize = 48
	if len(data) < headerSize {
		return nil, errors.New("data too short to be valid chunk")
	}

	magic := binary.BigEndian.Uint32(data[0:4])
	if magic != 0xDEADBEEF {
		return nil, errors.New("invalid magic number in chunk")
	}

	chunk := &Chunk{}
	chunk.SequenceNum = binary.BigEndian.Uint32(data[4:8])
	chunk.TotalChunks = binary.BigEndian.Uint32(data[8:12])
	chunk.ChunkSize = binary.BigEndian.Uint32(data[12:16])
	copy(chunk.Checksum[:], data[16:32])
	chunk.Timestamp = int64(binary.BigEndian.Uint64(data[32:40]))

	if len(data) < int(headerSize+chunk.ChunkSize) {
		return nil, errors.New("chunk data size mismatch")
	}

	chunk.Data = make([]byte, chunk.ChunkSize)
	copy(chunk.Data, data[headerSize:headerSize+chunk.ChunkSize])

	if !chunk.ValidateChecksum() {
		return nil, errors.New("checksum validation failed")
	}

	return chunk, nil
}

// ValidateChecksum compares MD5 checksum with actual data hash
func (c *Chunk) ValidateChecksum() bool {
	h := md5.New()
	h.Write(c.Data)
	expected := h.Sum(nil)
	for i := 0; i < 16; i++ {
		if c.Checksum[i] != expected[i] {
			return false
		}
	}
	return true
}
