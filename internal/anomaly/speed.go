package anomaly

import (
	"fmt"
	"math"

	"github.com/octoultra/fit-cleaner/internal/fit"
	"github.com/octoultra/fit-cleaner/internal/segment"
)

// SpeedDetector обнаруживает невозможную скорость
type SpeedDetector struct{}

func NewSpeedDetector() *SpeedDetector {
	return &SpeedDetector{}
}

func (d *SpeedDetector) Detect(records []fit.Record, cfg *Config) []segment.Observation {
	var obs []segment.Observation

	for i := 1; i < len(records); i++ {
		prev := records[i-1]
		curr := records[i]

		if !curr.Valid || !prev.Valid {
			continue
		}

		// Пропускаем записи без позиции
		if !curr.HasPosition() || !prev.HasPosition() {
			continue
		}

		dt := curr.Timestamp.Sub(prev.Timestamp).Seconds()
		if dt <= 0 {
			continue
		}

		// Расстояние между точками (haversine)
		dist := haversine(prev.Latitude, prev.Longitude, curr.Latitude, curr.Longitude)
		speed := dist / dt

		// Используем записанную скорость из FIT, если GPS-скорость недоступна
		// и расстояние слишком мало для точного вычисления
		if dist < 1.0 && curr.Speed > 0 {
			speed = curr.Speed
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

// haversine вычисляет расстояние между двумя точками в метрах
func haversine(lat1, lon1, lat2, lon2 float64) float64 {
	const R = 6371000 // радиус Земли в метрах

	toRad := math.Pi / 180
	φ1 := lat1 * toRad
	φ2 := lat2 * toRad
	Δφ := (lat2 - lat1) * toRad
	Δλ := (lon2 - lon1) * toRad

	a := math.Sin(Δφ/2)*math.Sin(Δφ/2) +
		math.Cos(φ1)*math.Cos(φ2)*
			math.Sin(Δλ/2)*math.Sin(Δλ/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return R * c
}
