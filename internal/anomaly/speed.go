package anomaly

import (
	"fmt"
	"math"

	"github.com/octoultra/fit-cleaner/internal/fit"
	"github.com/octoultra/fit-cleaner/internal/segment"
)

type SpeedDetector struct{}

func NewSpeedDetector() *SpeedDetector {
	return &SpeedDetector{}
}

func (d *SpeedDetector) Detect(records []fit.Record, cfg *Config) []segment.Observation {
	var obs []segment.Observation

	for i := range records {
		if !records[i].Valid {
			continue
		}

		speed := records[i].CalcSpeed

		// Пропускаем нулевую скорость (нет движения или нет координат)
		if speed <= 0.1 {
			continue
		}

		var severity segment.Severity
		var confidence float64
		var message string

		switch {
		case speed > cfg.SpeedError:
			severity = segment.SeverityError
			confidence = math.Min(1.0, speed/cfg.SpeedError)
			message = fmt.Sprintf("impossible speed: %.2f m/s (threshold: %.2f)", speed, cfg.SpeedError)
		case speed > cfg.SpeedWarning:
			severity = segment.SeverityWarning
			confidence = math.Min(0.8, speed/cfg.SpeedWarning)
			message = fmt.Sprintf("high speed: %.2f m/s (threshold: %.2f)", speed, cfg.SpeedWarning)
		default:
			continue
		}

		obs = append(obs, segment.Observation{
			RecordIndex: i,
			Detector:    segment.DetectorSpeed,
			Severity:    severity,
			Confidence:  confidence,
			Message:     message,
		})
	}

	return obs
}
