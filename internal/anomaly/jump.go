package anomaly

import (
	"fmt"
	"math"

	"github.com/octoultra/fit-cleaner/internal/fit"
	"github.com/octoultra/fit-cleaner/internal/segment"
)

type JumpDetector struct{}

func NewJumpDetector() *JumpDetector {
	return &JumpDetector{}
}

func (d *JumpDetector) Detect(records []fit.Record, cfg *Config) []segment.Observation {
	var obs []segment.Observation

	for i := 1; i < len(records); i++ {
		if !records[i].Valid || !records[i-1].Valid {
			continue
		}
		if !records[i].HasPosition() || !records[i-1].HasPosition() {
			continue
		}

		dt := records[i].Timestamp.Sub(records[i-1].Timestamp).Seconds()
		if dt <= 0 {
			continue
		}

		dist := fit.Haversine(records[i-1].Latitude, records[i-1].Longitude,
			records[i].Latitude, records[i].Longitude)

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
