package transport

import (
	"context"
	"fmt"
	"log"
	"net"
	"sync"
	"time"
)

type TCPProtocol struct {
	conn      net.Conn
	writeMu   sync.Mutex
	telemetry *Telemetry
}

func NewTCPProtocol() *TCPProtocol {
	return &TCPProtocol{
		telemetry: nil, // can be set later
	}
}

func (t *TCPProtocol) SetTelemetry(telemetry *Telemetry) {
	t.telemetry = telemetry
}

func (t *TCPProtocol) Dial(ctx context.Context, addr string) error {
	var d net.Dialer
	conn, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		return err
	}
	t.conn = conn
	return nil
}

func (t *TCPProtocol) Send(data []byte) error {
	if t.conn == nil {
		return fmt.Errorf("TCP connection is nil")
	}

	t.writeMu.Lock()
	defer t.writeMu.Unlock()

	n, err := t.conn.Write(data)
	if err != nil {
		return err
	}

	if t.telemetry != nil {
		t.telemetry.RecordPacketSent(0, int64(n)) // packetID 0 for TCP stream data
	}

	log.Printf("[TCP] Sent %d bytes", n)
	return nil
}

func (t *TCPProtocol) Receive(ctx context.Context) ([]byte, error) {
	if t.conn == nil {
		return nil, fmt.Errorf("TCP connection is nil")
	}

	buf := make([]byte, 256*1024) // adjust buffer size as needed

	t.conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	n, err := t.conn.Read(buf)
	if err != nil {
		return nil, err
	}

	return buf[:n], nil
}

func (t *TCPProtocol) Close() error {
	if t.conn != nil {
		return t.conn.Close()
	}
	return nil
}

func (t *TCPProtocol) Name() string {
	return "TCP"
}
