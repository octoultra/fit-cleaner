package anomaly

import (
	"github.com/octoultra/fit-cleaner/internal/fit"
	"github.com/octoultra/fit-cleaner/internal/segment"
)

// FreezeDetector обнаруживает застывшие GPS-координаты при движении
type FreezeDetector struct{}

func NewFreezeDetector() *FreezeDetector {
	return &FreezeDetector{}
}

func (d *FreezeDetector) Detect(records []fit.Record, cfg *Config) []segment.Observation {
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

		// Три одинаковые позиции подряд
		if r0.Latitude == r1.Latitude && r0.Longitude == r1.Longitude &&
			r1.Latitude == r2.Latitude && r1.Longitude == r2.Longitude {

			// Но при этом есть признаки движения
			moving := false
			if r2.Cadence > 0 || r2.Speed > 0.5 {
				moving = true
			}

			if moving {
				obs = append(obs, segment.Observation{
					RecordIndex: i - 1,
					Detector:    segment.DetectorFreeze,
					Severity:    segment.SeverityWarning,
					Confidence:  0.7,
					Message:     "GPS freeze while moving detected",
				})
				obs = append(obs, segment.Observation{
					RecordIndex: i,
					Detector:    segment.DetectorFreeze,
					Severity:    segment.SeverityWarning,
					Confidence:  0.7,
					Message:     "GPS freeze while moving detected",
				})
			}
		}
	}

	return obs
}
