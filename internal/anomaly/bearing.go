package anomaly

import (
	"fmt"
	"math"

	"github.com/octoultra/fit-cleaner/internal/fit"
	"github.com/octoultra/fit-cleaner/internal/segment"
)

// BearingDetector обнаруживает невозможные изменения направления
type BearingDetector struct{}

func NewBearingDetector() *BearingDetector {
	return &BearingDetector{}
}

func (d *BearingDetector) Detect(records []fit.Record, cfg *Config) []segment.Observation {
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

		dt := r2.Timestamp.Sub(r0.Timestamp).Seconds()
		if dt <= 0 || dt > 5.0 { // только короткие интервалы
			continue
		}

		b1 := bearing(r0.Latitude, r0.Longitude, r1.Latitude, r1.Longitude)
		b2 := bearing(r1.Latitude, r1.Longitude, r2.Latitude, r2.Longitude)

		diff := math.Abs(b2 - b1)
		if diff > 180 {
			diff = 360 - diff
		}

		// Порог: 120 градусов за 2 секунды — невозможно
		if diff > 120 {
			confidence := math.Min(1.0, diff/180.0)
			obs = append(obs, segment.Observation{
				RecordIndex: i,
				Detector:    segment.DetectorBearing,
				Severity:    segment.SeverityError,
				Confidence:  confidence,
				Message:     fmt.Sprintf("impossible bearing change: %.0f° in %.1fs", diff, dt),
			})
		}
	}

	return obs
}

// bearing вычисляет направление от точки 1 к точке 2 в градусах (0-360)
func bearing(lat1, lon1, lat2, lon2 float64) float64 {
	toRad := math.Pi / 180
	φ1 := lat1 * toRad
	φ2 := lat2 * toRad
	Δλ := (lon2 - lon1) * toRad

	y := math.Sin(Δλ) * math.Cos(φ2)
	x := math.Cos(φ1)*math.Sin(φ2) - math.Sin(φ1)*math.Cos(φ2)*math.Cos(Δλ)

	θ := math.Atan2(y, x)
	brng := θ * 180 / math.Pi
	if brng < 0 {
		brng += 360
	}
	return brng
}
