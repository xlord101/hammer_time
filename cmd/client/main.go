package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"hammertime-4/internal/application"
	"hammertime-4/internal/config"
	"hammertime-4/internal/transport"
)

const FixedChunkSize = 64 * 1024 // 64 KB fixed chunk size

func main() {
	serverAddr := flag.String("server", "", "Server address (ip:port)")
	filePath := flag.String("file", "", "File to send")
	flag.Parse()

	if *serverAddr == "" || *filePath == "" {
		fmt.Println("Usage: client -server <ip:port> -file <file_path>")
		os.Exit(1)
	}

	cfg, err := config.LoadClientConfig("config/client.json")
	if err != nil {
		fmt.Println("Using default config because:", err)
		cfg = config.DefaultClientConfig()
	}

	fmt.Printf("Fixed chunk size set to %d bytes\n", FixedChunkSize)

	chunker := application.NewChunkerWithSize(FixedChunkSize)
	chunks, err := chunker.ChunkFile(*filePath)
	if err != nil {
		log.Fatalf("Failed to chunk file: %v", err)
	}

	fmt.Printf("✓ File chunked into %d chunks\n", len(chunks))

	thresholds := map[string]float64{
		"rtt":    float64(cfg.Thresholds.RTTThresholdMs),
		"loss":   float64(cfg.Thresholds.PacketLossThreshold),
		"jitter": float64(cfg.Thresholds.JitterThresholdMs),
	}
	cooldown := cfg.Thresholds.SwitchCooldownSecs

	mgr := transport.NewManager(thresholds, cooldown)
	mgr.SetActiveProtocol("UDP")

	err = mgr.Dial(context.Background(), *serverAddr)
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer func() {
		if cerr := mgr.Close(); cerr != nil {
			log.Printf("Error closing connection: %v", cerr)
		}
	}()

	fmt.Printf("✓ Connected using %s\n", mgr.GetActiveProtocol())

	startTime := time.Now()
	totalBytesSent := 0

	for i, chunk := range chunks {
		chunk.Timestamp = time.Now().UnixMilli()

		if i%10 == 0 {
			mgr.EvaluateSwitch()
		}

		encoded := chunk.Encode()

		err := mgr.Send(encoded)
		if err != nil {
			log.Printf("Error sending chunk %d: %v", i, err)
			continue
		}

		totalBytesSent += int(chunk.ChunkSize)

		if (i+1)%10 == 0 || i == 0 {
			elapsed := time.Since(startTime).Seconds()
			speedMBps := float64(totalBytesSent) / (elapsed * 1024 * 1024)
			fmt.Printf("\r[%s] Progress: %d/%d chunks | Speed: %.2f MB/s",
				mgr.GetActiveProtocol(), i+1, len(chunks), speedMBps)
		}
	}

	fmt.Printf("\n✓ File transfer completed in %.2f seconds\n", time.Since(startTime).Seconds())
	fmt.Printf("✓ Total bytes sent: %d\n", totalBytesSent)

	history := mgr.GetSwitchHistory()
	if len(history) > 0 {
		fmt.Println("\n✓ Protocol Switch History:")
		for _, event := range history {
			fmt.Printf("  [%s] %s → %s - %s\n",
				event.Timestamp.Format("15:04:05"),
				event.FromProto, event.ToProto,
				event.Reason)
		}
	}
}
