package fit

import "time"

type Record struct {
	Index     int
	Timestamp time.Time
	Latitude  float64
	Longitude float64
	Altitude  float64
	Distance  float64 // оригинальное из FIT (игнорируем)
	Speed     float64 // оригинальное из FIT (игнорируем)
	HeartRate uint8
	Cadence   uint8
	Power     uint16
	Valid     bool

	// Вычисленные поля
	CalcDistance float64 // накопленная дистанция, пересчитанная
	CalcSpeed    float64 // м/с, вычисленная по координатам
}

func (r *Record) HasPosition() bool {
	return !isNaN(r.Latitude) && !isNaN(r.Longitude) &&
		r.Latitude >= -90 && r.Latitude <= 90 &&
		r.Longitude >= -180 && r.Longitude <= 180
}

func isNaN(f float64) bool {
	return f != f
}
