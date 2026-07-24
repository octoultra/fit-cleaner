package anomaly

import (
	"fmt"

	"github.com/octoultra/fit-cleaner/internal/fit"
	"github.com/octoultra/fit-cleaner/internal/segment"
)

// ReturnJumpDetector обнаруживает паттерн телепортации GPS:
// A -> B -> C -> X -> A' (где C->X большой скачок, X->A' большой скачок, но C->A' маленький)
type ReturnJumpDetector struct{}

func NewReturnJumpDetector() *ReturnJumpDetector {
	return &ReturnJumpDetector{}
}

func (d *ReturnJumpDetector) Detect(records []fit.Record, cfg *Config) []segment.Observation {
	var obs []segment.Observation

	// Ищем паттерн из 5 точек
	for i := 2; i < len(records)-2; i++ {
		a := records[i-2]
		b := records[i-1]
		c := records[i]
		x := records[i+1]
		ap := records[i+2] // A'

		if !a.Valid || !b.Valid || !c.Valid || !x.Valid || !ap.Valid {
			continue
		}
		if !a.HasPosition() || !c.HasPosition() || !x.HasPosition() || !ap.HasPosition() {
			continue
		}

		// C -> X должен быть большим
		jumpCX := fit.Haversine(c.Latitude, c.Longitude, x.Latitude, x.Longitude)
		// X -> A' должен быть большим
		jumpXA := fit.Haversine(x.Latitude, x.Longitude, ap.Latitude, ap.Longitude)
		// C -> A' должен быть маленьким (возврат)
		distCA := fit.Haversine(c.Latitude, c.Longitude, ap.Latitude, ap.Longitude)

		minJump := cfg.JumpDistance * 0.8

		if jumpCX > minJump && jumpXA > minJump && distCA < minJump*0.5 {
			// Высокая уверенность — классический паттерн телепортации
			obs = append(obs, segment.Observation{
				RecordIndex: i + 1, // X
				Detector:    segment.DetectorReturnJump,
				Severity:    segment.SeverityError,
				Confidence:  0.95,
				Message:     fmt.Sprintf("return jump: %.0f m out, %.0f m back", jumpCX, jumpXA),
			})
			obs = append(obs, segment.Observation{
				RecordIndex: i + 2, // A'
				Detector:    segment.DetectorReturnJump,
				Severity:    segment.SeverityError,
				Confidence:  0.95,
				Message:     "return jump endpoint",
			})
		}
	}

	return obs
}
