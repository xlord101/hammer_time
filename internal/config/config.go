package config

import (
	"encoding/json"
	"os"
)

type Thresholds struct {
	RTTThresholdMs      int     `json:"rtt_threshold_ms"`
	PacketLossThreshold float64 `json:"packet_loss_threshold"`
	JitterThresholdMs   int     `json:"jitter_threshold_ms"`
	SwitchCooldownSecs  int     `json:"switch_cooldown_secs"`
	RecoveryThresholdSecs int   `json:"recovery_threshold_secs"`
}

type ServerConfig struct {
	Port       int        `json:"port"`
	SaveDir    string     `json:"save_dir"`
	Thresholds Thresholds `json:"thresholds"`
}

type ClientConfig struct {
	ServerAddr string     `json:"server_addr"`
	Thresholds Thresholds `json:"thresholds"`
}

func LoadServerConfig(path string) (*ServerConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg ServerConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func LoadClientConfig(path string) (*ClientConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg ClientConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func DefaultServerConfig() *ServerConfig {
	return &ServerConfig{
		Port:    443,
		SaveDir: "received_files",
		Thresholds: Thresholds{
			RTTThresholdMs:       500,
			PacketLossThreshold:  5.0,
			JitterThresholdMs:    100,
			SwitchCooldownSecs:   10,
			RecoveryThresholdSecs: 30,
		},
	}
}

func DefaultClientConfig() *ClientConfig {
	return &ClientConfig{
		ServerAddr: "localhost:443",
		Thresholds: Thresholds{
			RTTThresholdMs:       500,
			PacketLossThreshold:  5.0,
			JitterThresholdMs:    100,
			SwitchCooldownSecs:   10,
			RecoveryThresholdSecs: 30,
		},
	}
}
