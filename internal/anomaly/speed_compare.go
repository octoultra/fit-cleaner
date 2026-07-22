package anomaly

import (
	"fmt"
	"math"

	"github.com/octoultra/fit-cleaner/internal/fit"
	"github.com/octoultra/fit-cleaner/internal/segment"
)

// SpeedCompareDetector сравнивает GPS-скорость и записанную скорость из FIT
type SpeedCompareDetector struct{}

func NewSpeedCompareDetector() *SpeedCompareDetector {
	return &SpeedCompareDetector{}
}

func (d *SpeedCompareDetector) Detect(records []fit.Record, cfg *Config) []segment.Observation {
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

		// Нужна записанная скорость из FIT
		if curr.Speed == 0 {
			continue
		}

		dt := curr.Timestamp.Sub(prev.Timestamp).Seconds()
		if dt <= 0 {
			continue
		}

		dist := haversine(prev.Latitude, prev.Longitude, curr.Latitude, curr.Longitude)
		gpsSpeed := dist / dt

		// Сравниваем GPS-скорость и записанную скорость
		if gpsSpeed > 0.1 && curr.Speed > 0.1 {
			ratio := gpsSpeed / curr.Speed
			if ratio < 0.5 || ratio > 2.0 {
				confidence := math.Abs(1.0-ratio) * 0.5
				if confidence > 1.0 {
					confidence = 1.0
				}

				obs = append(obs, segment.Observation{
					RecordIndex: i,
					Detector:    segment.DetectorSpeedCompare,
					Severity:    segment.SeverityWarning,
					Confidence:  confidence,
					Message:     fmt.Sprintf("speed mismatch: GPS %.2f vs recorded %.2f m/s", gpsSpeed, curr.Speed),
				})
			}
		}
	}

	return obs
}
