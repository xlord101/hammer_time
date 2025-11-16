package transport

import (
	"context"
	"encoding/binary"
	"fmt"
	"log"
	"net"
	"sync"
	"time"
)

const (
	ACK_TIMEOUT     = 500 * time.Millisecond
	MAX_RETRIES     = 5
	MAX_PACKET_SIZE = 256*1024 + 48
	ACK_MARKER      = 0xACACACAC
)

// AckablePacket tracks sent packet info for retransmission and telemetry
type AckablePacket struct {
	PacketID   uint32
	Data       []byte
	SentTime   time.Time
	RetryCount int
}

type UDPProtocol struct {
	conn         *net.UDPConn
	addr         *net.UDPAddr
	writeMu      sync.Mutex
	sendWindow   map[uint32]*AckablePacket
	windowMu     sync.RWMutex
	ackCh        chan uint32
	closeCh      chan struct{}
	nextPacketID uint32
	idMu         sync.Mutex
	telemetry    *Telemetry
}

func NewUDPProtocol() *UDPProtocol {
	return &UDPProtocol{
		sendWindow:   make(map[uint32]*AckablePacket),
		ackCh:        make(chan uint32, 1000),
		closeCh:      make(chan struct{}),
		nextPacketID: 1,
		telemetry:    nil, // may be set later by SetTelemetry
	}
}

func (u *UDPProtocol) SetTelemetry(t *Telemetry) {
	u.telemetry = t
}

func (u *UDPProtocol) Dial(ctx context.Context, addr string) error {
	udpAddr, err := net.ResolveUDPAddr("udp", addr)
	if err != nil {
		return err
	}
	conn, err := net.DialUDP("udp", nil, udpAddr)
	if err != nil {
		return err
	}
	u.conn = conn
	u.addr = udpAddr

	go u.receiveLoop()
	go u.retransmitLoop()

	return nil
}

func (u *UDPProtocol) getNextPacketID() uint32 {
	u.idMu.Lock()
	defer u.idMu.Unlock()
	id := u.nextPacketID
	u.nextPacketID++
	return id
}

func (u *UDPProtocol) Send(data []byte) error {
	u.writeMu.Lock()
	defer u.writeMu.Unlock()

	if u.conn == nil {
		return fmt.Errorf("UDP connection is nil")
	}

	packetID := u.getNextPacketID()

	packet := make([]byte, 4+len(data))
	binary.BigEndian.PutUint32(packet[0:4], packetID)
	copy(packet[4:], data)

	u.windowMu.Lock()
	u.sendWindow[packetID] = &AckablePacket{
		PacketID:   packetID,
		Data:       packet,
		SentTime:   time.Now(),
		RetryCount: 0,
	}
	u.windowMu.Unlock()

	if u.telemetry != nil {
		u.telemetry.RecordPacketSent(packetID, int64(len(packet)))
	}

	_, err := u.conn.Write(packet)
	if err != nil {
		return err
	}

	log.Printf("[UDP] Sent packet ID %d (%d bytes)", packetID, len(packet))
	return nil
}

func (u *UDPProtocol) receiveLoop() {
	buf := make([]byte, MAX_PACKET_SIZE)
	for {
		select {
		case <-u.closeCh:
			return
		default:
		}

		u.conn.SetReadDeadline(time.Now().Add(3 * time.Second))
		n, _, err := u.conn.ReadFromUDP(buf)
		if err != nil {
			continue
		}

		if n >= 8 {
			ackMarker := binary.BigEndian.Uint32(buf[0:4])
			if ackMarker == ACK_MARKER {
				packetID := binary.BigEndian.Uint32(buf[4:8])
				select {
				case u.ackCh <- packetID:
					log.Printf("[UDP] Received ACK for packet ID %d", packetID)
				default:
					log.Printf("[UDP] ACK channel full, dropping ACK %d", packetID)
				}
			}
		}
	}
}

func (u *UDPProtocol) retransmitLoop() {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-u.closeCh:
			return
		case ackID := <-u.ackCh:
			u.windowMu.Lock()
			delete(u.sendWindow, ackID)
			u.windowMu.Unlock()

			if u.telemetry != nil {
				u.telemetry.RecordPacketAcked(ackID)
			}

		case <-ticker.C:
			u.windowMu.Lock()
			now := time.Now()
			for id, pkt := range u.sendWindow {
				if now.Sub(pkt.SentTime) > ACK_TIMEOUT {
					if pkt.RetryCount < MAX_RETRIES {
						_, err := u.conn.Write(pkt.Data)
						if err != nil {
							log.Printf("[UDP] Retransmit error for packet %d: %v", id, err)
						} else {
							pkt.RetryCount++
							pkt.SentTime = now
							log.Printf("[UDP] Retransmitted packet ID %d (retry %d/%d)", id, pkt.RetryCount, MAX_RETRIES)
						}
					} else {
						log.Printf("[UDP] Packet ID %d exceeded max retries, dropping", id)
						delete(u.sendWindow, id)
					}
				}
			}
			u.windowMu.Unlock()
		}
	}
}

func (u *UDPProtocol) Receive(ctx context.Context) ([]byte, error) {
	if u.conn == nil {
		return nil, fmt.Errorf("UDP connection is nil")
	}

	buf := make([]byte, MAX_PACKET_SIZE)

	u.conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	n, err := u.conn.Read(buf)
	if err != nil {
		return nil, err
	}

	return buf[:n], nil
}

func (u *UDPProtocol) Close() error {
	close(u.closeCh)
	time.Sleep(100 * time.Millisecond) // allow cleanup
	if u.conn != nil {
		return u.conn.Close()
	}
	return nil
}

func (u *UDPProtocol) Name() string {
	return "UDP"
}
