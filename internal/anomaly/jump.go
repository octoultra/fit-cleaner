package anomaly

import (
	"fmt"
	"math"

	"github.com/octoultra/fit-cleaner/internal/fit"
	"github.com/octoultra/fit-cleaner/internal/segment"
)

// JumpDetector обнаруживает резкие скачки позиции
type JumpDetector struct{}

func NewJumpDetector() *JumpDetector {
	return &JumpDetector{}
}

func (d *JumpDetector) Detect(records []fit.Record, cfg *Config) []segment.Observation {
	var obs []segment.Observation

	for i := 1; i < len(records); i++ {
		prev := records[i-1]
		curr := records[i]

		if !curr.Valid || !prev.Valid {
			continue
		}
		if !curr.HasPosition() || !prev.HasPosition() {
			continue
		}

		dt := curr.Timestamp.Sub(prev.Timestamp).Seconds()
		if dt <= 0 {
			continue
		}

		dist := haversine(prev.Latitude, prev.Longitude, curr.Latitude, curr.Longitude)

		// Скачок: большое расстояние за короткое время
		// Порог: cfg.JumpDistance метров за 1 секунду
		if dt <= 2.0 && dist > cfg.JumpDistance {
			confidence := math.Min(1.0, dist/(cfg.JumpDistance*3))
			obs = append(obs, segment.Observation{
				RecordIndex: i,
				Detector:    segment.DetectorJump,
				Severity:    segment.SeverityError,
				Confidence:  confidence,
				Message:     fmt.Sprintf("position jump: %.0f m in %.1f s", dist, dt),
			})
		}
	}

	return obs
}
