package transport

import (
	"fmt"
	"log"
)

type Monitor struct {
	rtt        float64
	packetLoss float64
	jitter     float64
}

func NewMonitor() *Monitor {
	return &Monitor{}
}

func (m *Monitor) UpdateMetrics(rtt, packetLoss, jitter float64) {
	m.rtt = rtt
	m.packetLoss = packetLoss
	m.jitter = jitter
	log.Printf("[Monitor] RTT=%.2f ms, PacketLoss=%.2f%%, Jitter=%.2f ms", rtt, packetLoss, jitter)
}

func (m *Monitor) ShouldSwitchToTCP(thresholds map[string]int) bool {
	rttThreshold := float64(thresholds["rtt_threshold_ms"])
	lossThreshold := float64(thresholds["packet_loss_threshold"])
	jitterThreshold := float64(thresholds["jitter_threshold_ms"])

	// Switch to TCP if:
	// 1. RTT exceeds threshold (network lag)
	// 2. Packet loss exceeds threshold (unreliability)
	// 3. Jitter exceeds threshold (inconsistent latency)

	if m.rtt > rttThreshold {
		log.Printf("[Monitor] RTT %.2f ms exceeds threshold %.2f ms", m.rtt, rttThreshold)
		return true
	}

	if m.packetLoss > lossThreshold {
		log.Printf("[Monitor] Packet loss %.2f%% exceeds threshold %.2f%%", m.packetLoss, lossThreshold)
		return true
	}

	if m.jitter > jitterThreshold {
		log.Printf("[Monitor] Jitter %.2f ms exceeds threshold %.2f ms", m.jitter, jitterThreshold)
		return true
	}

	return false
}

func (m *Monitor) GetMetricsString() string {
	return fmt.Sprintf("RTT: %.2f ms, Loss: %.2f%%, Jitter: %.2f ms", m.rtt, m.packetLoss, m.jitter)
}
