package predictive

import (
	"log"
	"os"
)

type ProtocolPredictor struct {
	modelPath string
}

func NewProtocolPredictor(modelPath string) (*ProtocolPredictor, error) {
	pp := &ProtocolPredictor{
		modelPath: modelPath,
	}

	if _, err := os.Stat(pp.modelPath); os.IsNotExist(err) {
		log.Printf("Warning: Model file not found at %s. Using heuristic fallback.\n", pp.modelPath)
		return pp, nil
	}

	// NOTE: No native Go joblib support
	// Model prediction will be heuristic
	return pp, nil
}

// PredictProtocol uses heuristic logic simulating ML prediction
func (pp *ProtocolPredictor) PredictProtocol(chunkSize float64, interArrivalTime float64) string {
	// Example heuristic based on your RF model

	if chunkSize > 2048 && interArrivalTime < 50 {
		return "UDP"
	} else if interArrivalTime > 100 {
		return "TCP"
	} else if chunkSize < 1024 {
		return "TCP"
	}
	return "UDP"
}

// PredictProtocolWithConfidence returns protocol and simplified confidence score
func (pp *ProtocolPredictor) PredictProtocolWithConfidence(chunkSize float64, interArrivalTime float64) (string, float64) {
	protocol := pp.PredictProtocol(chunkSize, interArrivalTime)

	confidence := 0.7
	if protocol == "UDP" && interArrivalTime < 30 {
		confidence = 0.95
	} else if protocol == "TCP" && interArrivalTime > 150 {
		confidence = 0.90
	}

	return protocol, confidence
}
