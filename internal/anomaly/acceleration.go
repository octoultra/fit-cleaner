package anomaly

import (
	"fmt"
	"math"

	"github.com/octoultra/fit-cleaner/internal/fit"
	"github.com/octoultra/fit-cleaner/internal/segment"
)

// AccelerationDetector обнаруживает невозможное ускорение
type AccelerationDetector struct{}

func NewAccelerationDetector() *AccelerationDetector {
	return &AccelerationDetector{}
}

func (d *AccelerationDetector) Detect(records []fit.Record, cfg *Config) []segment.Observation {
	var obs []segment.Observation

	for i := 2; i < len(records); i++ {
		r0 := records[i-2]
		r1 := records[i-1]
		r2 := records[i]

		if !r0.Valid || !r1.Valid || !r2.Valid {
			continue
		}
		if !r0.HasPosition() || !r1.HasPosition() || !r2.HasPosition() {
			continue
		}

		dt1 := r1.Timestamp.Sub(r0.Timestamp).Seconds()
		dt2 := r2.Timestamp.Sub(r1.Timestamp).Seconds()
		if dt1 <= 0 || dt2 <= 0 {
			continue
		}

		dist1 := haversine(r0.Latitude, r0.Longitude, r1.Latitude, r1.Longitude)
		dist2 := haversine(r1.Latitude, r1.Longitude, r2.Latitude, r2.Longitude)

		speed1 := dist1 / dt1
		speed2 := dist2 / dt2

		accel := (speed2 - speed1) / dt2
		accelAbs := math.Abs(accel)

		// Пороги ускорения (м/с²)
		var threshold float64
		switch cfg.Profile {
		case "run":
			threshold = 15.0 // ~1.5g
		case "ride":
			threshold = 20.0 // ~2g
		case "walk":
			threshold = 8.0
		default:
			threshold = 15.0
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
