package application

import (
    "crypto/md5"
    "fmt"
    "os"
)

type Chunker struct {
    chunkSize int
}

func NewChunkerWithSize(size int) *Chunker {
    return &Chunker{chunkSize: size}
}

func (c *Chunker) ChunkFile(filePath string) ([]*Chunk, error) {
    file, err := os.ReadFile(filePath)
    if err != nil {
        return nil, fmt.Errorf("failed to read file: %w", err)
    }

    totalChunks := (len(file) + c.chunkSize - 1) / c.chunkSize
    chunks := make([]*Chunk, 0, totalChunks)

    for i := 0; i < totalChunks; i++ {
        start := i * c.chunkSize
        end := start + c.chunkSize
        if end > len(file) {
            end = len(file)
        }

        chunkData := file[start:end]
        checksum := md5.Sum(chunkData)

        chunk := &Chunk{
            SequenceNum: uint32(i),
            TotalChunks: uint32(totalChunks),
            ChunkSize:   uint32(len(chunkData)),
            Data:        chunkData,
            Checksum:    checksum,
            Timestamp:   0,
        }
        chunks = append(chunks, chunk)
    }

    return chunks, nil
}
