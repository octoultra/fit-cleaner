package anomaly

import (
	"fmt"

	"github.com/octoultra/fit-cleaner/internal/fit"
	"github.com/octoultra/fit-cleaner/internal/segment"
)

// DistanceDetector обнаруживает регрессию накопленного расстояния
type DistanceDetector struct{}

func NewDistanceDetector() *DistanceDetector {
	return &DistanceDetector{}
}

func (d *DistanceDetector) Detect(records []fit.Record, cfg *Config) []segment.Observation {
	var obs []segment.Observation
	var lastDist float64

	for i, rec := range records {
		if !rec.Valid {
			continue
		}

		// Пропускаем записи без расстояния
		if rec.Distance == 0 && lastDist == 0 {
			lastDist = rec.Distance
			continue
		}

		if rec.Distance < lastDist {
			obs = append(obs, segment.Observation{
				RecordIndex: i,
				Detector:    segment.DetectorDistance,
				Severity:    segment.SeverityError,
				Confidence:  0.9,
				Message:     fmt.Sprintf("distance regression: %.2f -> %.2f", lastDist, rec.Distance),
			})
		}

		lastDist = rec.Distance
	}

	return obs
}
