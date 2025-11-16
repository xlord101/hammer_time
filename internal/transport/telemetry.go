package transport

import (
	"log"
	"math"
	"sync"
	"time"
)

type Telemetry struct {
	mu                sync.RWMutex
	rttSamples        []float64
	packetSent        int
	packetAcked       int
	bytesTransferred  int64
	startTime         time.Time
	lastAckTimestamp  map[uint32]time.Time // packetID to ACK time, for RTT calc
	lastSendTimestamp map[uint32]time.Time // packetID to Send time
}

func NewTelemetry() *Telemetry {
	return &Telemetry{
		rttSamples:        []float64{},
		startTime:         time.Now(),
		lastAckTimestamp:  make(map[uint32]time.Time),
		lastSendTimestamp: make(map[uint32]time.Time),
	}
}

func (t *Telemetry) RecordPacketSent(packetID uint32, bytes int64) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.packetSent++
	t.bytesTransferred += bytes
	t.lastSendTimestamp[packetID] = time.Now()
}

func (t *Telemetry) RecordPacketAcked(packetID uint32) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.packetAcked++
	ackTime := time.Now()
	sendTime, ok := t.lastSendTimestamp[packetID]
	if ok {
		rt := ackTime.Sub(sendTime).Seconds() * 1000 // ms
		t.rttSamples = append(t.rttSamples, rt)
		if len(t.rttSamples) > 100 {
			t.rttSamples = t.rttSamples[1:]
		}
		delete(t.lastSendTimestamp, packetID)
		t.lastAckTimestamp[packetID] = ackTime
	}
}

func (t *Telemetry) GetAverageRTT() float64 {
	t.mu.RLock()
	defer t.mu.RUnlock()
	if len(t.rttSamples) == 0 {
		return 0
	}
	sum := 0.0
	for _, v := range t.rttSamples {
		sum += v
	}
	return sum / float64(len(t.rttSamples))
}

func (t *Telemetry) GetJitter() float64 {
	t.mu.RLock()
	defer t.mu.RUnlock()
	n := len(t.rttSamples)
	if n == 0 {
		return 0
	}
	mean := t.GetAverageRTT()
	var varianceSum float64
	for _, v := range t.rttSamples {
		d := v - mean
		varianceSum += d * d
	}
	return math.Sqrt(varianceSum / float64(n))
}

func (t *Telemetry) GetPacketLossPercent() float64 {
	t.mu.RLock()
	defer t.mu.RUnlock()
	if t.packetSent == 0 {
		return 0
	}
	lost := t.packetSent - t.packetAcked
	return (float64(lost) / float64(t.packetSent)) * 100
}

func (t *Telemetry) GetTransferSpeedMbps() float64 {
	t.mu.RLock()
	defer t.mu.RUnlock()
	secs := time.Since(t.startTime).Seconds()
	if secs == 0 {
		return 0
	}
	mbits := float64(t.bytesTransferred*8) / 1e6
	return mbits / secs
}

func (t *Telemetry) Print() {
	log.Printf("Telemetry: RTT=%.2f ms, Jitter=%.2f ms, Loss=%.2f%%, Speed=%.2f Mbps",
		t.GetAverageRTT(), t.GetJitter(), t.GetPacketLossPercent(), t.GetTransferSpeedMbps())
}
