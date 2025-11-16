package main

import (
	"encoding/binary"
	"fmt"
	"log"
	"net"
	"os"
	"sync"
	"time"

	"hammertime-4/internal/application"
	"hammertime-4/internal/config"
	"hammertime-4/internal/transport"
)

func main() {
	cfg, err := config.LoadServerConfig("config/server.json")
	if err != nil {
		fmt.Println("Using default config because:", err)
		cfg = config.DefaultServerConfig()
	}
	fmt.Printf("Using server config: %+v\n", cfg)

	err = os.MkdirAll(cfg.SaveDir, 0755)
	if err != nil {
		log.Fatalf("Failed to create save directory: %v", err)
	}

	addr := fmt.Sprintf(":%d", cfg.Port)

	udpAddr, err := net.ResolveUDPAddr("udp", addr)
	if err != nil {
		log.Fatalf("Failed to resolve UDP address: %v", err)
	}

	conn, err := net.ListenUDP("udp", udpAddr)
	if err != nil {
		log.Fatalf("Failed to listen UDP on %s: %v", addr, err)
	}
	defer conn.Close()
	fmt.Printf("✓ Server listening on UDP %s\n", addr)

	telemetry := transport.NewTelemetry()

	handleUDPConnection(conn, cfg.SaveDir, telemetry)
}

func handleUDPConnection(conn *net.UDPConn, saveDir string, telemetry *transport.Telemetry) {
	fileName := fmt.Sprintf("%s/received_file_udp_%d.dat", saveDir, os.Getpid())
	sequencer := application.NewChunkSequence()

	buf := make([]byte, 256*1024+48)
	totalChunks := 0
	processedPacketIDs := make(map[uint32]bool)
	var processedMu sync.RWMutex

	for {
		conn.SetReadDeadline(time.Now().Add(5 * time.Second))
		n, remoteAddr, err := conn.ReadFromUDP(buf)
		if err != nil {
			// Handle timeout vs other errors distinctly
			if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
				log.Printf("UDP read timeout – assuming end of transfer")
			} else {
				log.Printf("UDP read error: %v", err)
			}

			// If any chunks received and file is complete, reconstruct and save
			if totalChunks > 0 && sequencer.IsComplete() {
				reconstructed, err := sequencer.ReconstructFile()
				if err == nil {
					os.WriteFile(fileName, reconstructed, 0644)
					fmt.Printf("✓ UDP transfer complete: %d chunks from %s, saved to %s\n",
						totalChunks, remoteAddr, fileName)
				} else {
					log.Printf("Error reconstructing UDP file: %v", err)
				}
			} else {
				log.Printf("File incomplete: received %d chunks", totalChunks)
			}
			break
		}

		log.Printf("Received UDP packet of %d bytes from %s", n, remoteAddr)

		if n < 4 {
			log.Printf("Packet too small, skipping")
			continue
		}

		packetID := binary.BigEndian.Uint32(buf[0:4])
		chunkData := buf[4:n]

		processedMu.RLock()
		isDuplicate := processedPacketIDs[packetID]
		processedMu.RUnlock()

		if isDuplicate {
			log.Printf("Duplicate packet ID %d, sending ACK only", packetID)
		} else {
			chunk, cerr := application.DecodeChunk(chunkData)
			if cerr != nil {
				log.Printf("UDP decode chunk error: %v", cerr)
				continue
			}

			log.Printf("UDP chunk seq: %d, total: %d, size: %d bytes",
				chunk.SequenceNum, chunk.TotalChunks, chunk.ChunkSize)

			if !chunk.ValidateChecksum() {
				log.Printf("Checksum mismatch for chunk %d from %s", chunk.SequenceNum, remoteAddr)
				continue
			}

			_, err := sequencer.RecordChunk(chunk)
			if err != nil {
				log.Printf("[Server] Warning: %v\n", err)
			}
			totalChunks++

			processedMu.Lock()
			processedPacketIDs[packetID] = true
			processedMu.Unlock()

			telemetry.RecordPacketAcked(packetID)
		}

		ackPacket := make([]byte, 8)
		binary.BigEndian.PutUint32(ackPacket[0:4], 0xACACACAC) // ACK marker
		binary.BigEndian.PutUint32(ackPacket[4:8], packetID)

		_, err = conn.WriteToUDP(ackPacket, remoteAddr)
		if err != nil {
			log.Printf("Error sending ACK for packet %d: %v", packetID, err)
		} else {
			log.Printf("Sent ACK for packet ID %d", packetID)
		}
	}
}
