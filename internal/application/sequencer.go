package application

import (
	"fmt"
	"log"
	"sync"
	"time"
)

type ChunkSequence struct {
	mu                sync.RWMutex
	receivedChunks    map[uint32]*Chunk
	totalChunks       uint32
	lastChunkTime     time.Time
	interArrivalTimes []float64
	chunkSizes        []float64
}

func NewChunkSequence() *ChunkSequence {
	return &ChunkSequence{
		receivedChunks:    make(map[uint32]*Chunk),
		interArrivalTimes: []float64{},
		chunkSizes:        []float64{},
		lastChunkTime:     time.Now(),
	}
}

func (cs *ChunkSequence) RecordChunk(chunk *Chunk) (float64, error) {
	cs.mu.Lock()
	defer cs.mu.Unlock()

	log.Printf("Attempting to record chunk: SeqNum=%d, TotalChunks=%d", chunk.SequenceNum, chunk.TotalChunks)

	if _, exists := cs.receivedChunks[chunk.SequenceNum]; exists {
		err := fmt.Errorf("duplicate chunk %d", chunk.SequenceNum)
		log.Printf("Warning: %v", err)
		return 0, err
	}

	currentTime := time.Now()
	interArrivalTime := currentTime.Sub(cs.lastChunkTime).Milliseconds()
	cs.lastChunkTime = currentTime

	cs.receivedChunks[chunk.SequenceNum] = chunk
	cs.totalChunks = chunk.TotalChunks

	cs.interArrivalTimes = append(cs.interArrivalTimes, float64(interArrivalTime))
	cs.chunkSizes = append(cs.chunkSizes, float64(chunk.ChunkSize))

	if len(cs.interArrivalTimes) > 100 {
		cs.interArrivalTimes = cs.interArrivalTimes[1:]
		cs.chunkSizes = cs.chunkSizes[1:]
	}

	log.Printf("Recorded chunk: SeqNum=%d, InterArrivalTime=%.2f ms, TotalReceived=%d", chunk.SequenceNum, float64(interArrivalTime), len(cs.receivedChunks))
	return float64(interArrivalTime), nil
}

func (cs *ChunkSequence) IsComplete() bool {
	cs.mu.RLock()
	defer cs.mu.RUnlock()

	if cs.totalChunks == 0 {
		return false
	}
	return uint32(len(cs.receivedChunks)) == cs.totalChunks
}

func (cs *ChunkSequence) ReconstructFile() ([]byte, error) {
	cs.mu.RLock()
	defer cs.mu.RUnlock()

	if !cs.IsComplete() {
		return nil, fmt.Errorf("cannot reconstruct: incomplete chunks %d/%d", len(cs.receivedChunks), cs.totalChunks)
	}

	result := make([]byte, 0)
	for i := uint32(0); i < cs.totalChunks; i++ {
		chunk, ok := cs.receivedChunks[i]
		if !ok {
			return nil, fmt.Errorf("missing chunk %d", i)
		}
		result = append(result, chunk.Data...)
	}
	return result, nil
}
