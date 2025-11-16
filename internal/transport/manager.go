package transport

import (
	"context"
	"log"
	"sync"
	"time"
)

type Protocol interface {
	Dial(ctx context.Context, addr string) error
	Send(data []byte) error
	Receive(ctx context.Context) ([]byte, error)
	Close() error
	Name() string
}

type SwitchEvent struct {
	Timestamp time.Time
	FromProto string
	ToProto   string
	Reason    string
}

type Manager struct {
	mu            sync.RWMutex
	tcp           Protocol
	udp           Protocol
	activeProto   Protocol
	telemetry     *Telemetry
	switchHistory []SwitchEvent
	lastSwitch    time.Time
	thresholds    map[string]float64 // rtt, loss, jitter as float64
	switchCooldown time.Duration
}

// NewManager creates a Manager with protocols, telemetry and thresholds
func NewManager(thresholds map[string]float64, cooldownSeconds int) *Manager {
	udp := NewUDPProtocol()
	tcp := NewTCPProtocol()
	mgr := &Manager{
		tcp:            tcp,
		udp:            udp,
		activeProto:    udp,
		telemetry:      NewTelemetry(),
		switchHistory:  []SwitchEvent{},
		lastSwitch:     time.Now().Add(-time.Hour),
		thresholds:     thresholds,
		switchCooldown: time.Duration(cooldownSeconds) * time.Second,
	}
	
	// Inject telemetry into UDP and TCP protocols if needed
	udp.SetTelemetry(mgr.telemetry)
	tcp.SetTelemetry(mgr.telemetry)

	return mgr
}

func (m *Manager) SetActiveProtocol(name string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	switch name {
	case "TCP":
		m.activeProto = m.tcp
	case "UDP":
		m.activeProto = m.udp
	default:
		m.activeProto = m.udp
	}
}

func (m *Manager) Dial(ctx context.Context, addr string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.activeProto.Dial(ctx, addr)
}

func (m *Manager) Send(data []byte) error {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.activeProto.Send(data)
}

func (m *Manager) Receive(ctx context.Context) ([]byte, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.activeProto.Receive(ctx)
}

func (m *Manager) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	_ = m.tcp.Close()
	_ = m.udp.Close()
	return nil
}

func (m *Manager) GetActiveProtocol() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.activeProto.Name()
}

func (m *Manager) GetSwitchHistory() []SwitchEvent {
	m.mu.RLock()
	defer m.mu.RUnlock()
	historyCopy := make([]SwitchEvent, len(m.switchHistory))
	copy(historyCopy, m.switchHistory)
	return historyCopy
}

// Call periodically or as needed with current telemetry metrics
func (m *Manager) EvaluateSwitch() {
	m.mu.Lock()
	defer m.mu.Unlock()

	elapsed := time.Since(m.lastSwitch)
	if elapsed < m.switchCooldown {
		return // cooldown in effect
	}

	rtt := m.telemetry.GetAverageRTT()
	loss := m.telemetry.GetPacketLossPercent()
	jitter := m.telemetry.GetJitter()

	log.Printf("[Manager] Current protocol: %s RTT=%.2f ms, Loss=%.2f%%, Jitter=%.2f ms",
		m.activeProto.Name(), rtt, loss, jitter)

	shouldSwitchToTCP := rtt > m.thresholds["rtt"] ||
		loss > m.thresholds["loss"] || jitter > m.thresholds["jitter"]

	if m.activeProto.Name() == "UDP" && shouldSwitchToTCP {
		m.switchHistory = append(m.switchHistory, SwitchEvent{
			Timestamp: time.Now(),
			FromProto: "UDP",
			ToProto:   "TCP",
			Reason:    "High RTT/loss/jitter detected",
		})
		m.activeProto = m.tcp
		m.lastSwitch = time.Now()
		log.Println("[Manager] Switching to TCP")
	} else if m.activeProto.Name() == "TCP" && !shouldSwitchToTCP {
		// Hysteresis (20% better in all params)
		if rtt < m.thresholds["rtt"]*0.8 &&
			loss < m.thresholds["loss"]*0.8 &&
			jitter < m.thresholds["jitter"]*0.8 {
			m.switchHistory = append(m.switchHistory, SwitchEvent{
				Timestamp: time.Now(),
				FromProto: "TCP",
				ToProto:   "UDP",
				Reason:    "Network conditions improved",
			})
			m.activeProto = m.udp
			m.lastSwitch = time.Now()
			log.Println("[Manager] Switching to UDP")
		}
	}
}
