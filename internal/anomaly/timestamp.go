package anomaly

import (
	"fmt"
	"time"

	"github.com/octoultra/fit-cleaner/internal/fit"
	"github.com/octoultra/fit-cleaner/internal/segment"
)

// TimestampDetector валидирует временные метки
type TimestampDetector struct{}

func NewTimestampDetector() *TimestampDetector {
	return &TimestampDetector{}
}

func (d *TimestampDetector) Detect(records []fit.Record, cfg *Config) []segment.Observation {
	var obs []segment.Observation
	var lastTime time.Time

	for i, rec := range records {
		if !rec.Valid {
			continue
		}

		// Дубликаты
		if !lastTime.IsZero() && rec.Timestamp.Equal(lastTime) {
			obs = append(obs, segment.Observation{
				RecordIndex: i,
				Detector:    segment.DetectorTimestamp,
				Severity:    segment.SeverityError,
				Confidence:  0.9,
				Message:     "duplicate timestamp",
			})
			continue
		}

		// Убывающие временные метки
		if !lastTime.IsZero() && rec.Timestamp.Before(lastTime) {
			obs = append(obs, segment.Observation{
				RecordIndex: i,
				Detector:    segment.DetectorTimestamp,
				Severity:    segment.SeverityError,
				Confidence:  1.0,
				Message:     "timestamp regression",
			})
			continue
		}

		// Слишком большие gaps (> 5 минут)
		if !lastTime.IsZero() {
			gap := rec.Timestamp.Sub(lastTime)
			if gap > 5*time.Minute {
				obs = append(obs, segment.Observation{
					RecordIndex: i,
					Detector:    segment.DetectorTimestamp,
					Severity:    segment.SeverityWarning,
					Confidence:  0.5,
					Message:     fmt.Sprintf("large timestamp gap: %v", gap),
				})
			}
		}

		lastTime = rec.Timestamp
	}

	return obs
}
