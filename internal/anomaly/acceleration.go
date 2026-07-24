package anomaly

import (
	"fmt"
	"math"

	"github.com/octoultra/fit-cleaner/internal/fit"
	"github.com/octoultra/fit-cleaner/internal/segment"
)

type AccelerationDetector struct{}

func NewAccelerationDetector() *AccelerationDetector {
	return &AccelerationDetector{}
}

func (d *AccelerationDetector) Detect(records []fit.Record, cfg *Config) []segment.Observation {
	var obs []segment.Observation

	for i := 2; i < len(records); i++ {
		if !records[i].Valid || !records[i-1].Valid || !records[i-2].Valid {
			continue
		}

		dt := records[i].Timestamp.Sub(records[i-2].Timestamp).Seconds()
		if dt <= 0 {
			continue
		}

		accel := (records[i].CalcSpeed - records[i-2].CalcSpeed) / dt
		accelAbs := math.Abs(accel)

		var threshold float64
		switch cfg.Profile {
		case "run":
			threshold = 5.0
		case "ride":
			threshold = 8.0
		case "walk":
			threshold = 3.0
		default:
			threshold = 5.0
		}

		if accelAbs > threshold {
			confidence := math.Min(1.0, accelAbs/(threshold*2))
			severity := segment.SeverityWarning
			if accelAbs > threshold*1.5 {
				severity = segment.SeverityError
			}

			obs = append(obs, segment.Observation{
				RecordIndex: i,
				Detector:    segment.DetectorAcceleration,
				Severity:    severity,
				Confidence:  confidence,
				Message:     fmt.Sprintf("impossible acceleration: %.2f m/s²", accel),
			})
		}
	}

	return obs
}
