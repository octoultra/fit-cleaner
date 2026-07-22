package fit

import "time"

// Record — упрощённое представление FIT record message
type Record struct {
	Index     int       // Порядковый номер в файле
	Timestamp time.Time // Время записи
	Latitude  float64   // Градусы, NaN если отсутствует
	Longitude float64   // Градусы, NaN если отсутствует
	Altitude  float64   // Метры
	Distance  float64   // Накопленное расстояние в метрах
	Speed     float64   // м/с из FIT (если записано)
	HeartRate uint8
	Cadence   uint8
	Power     uint16
	Valid     bool // Прошла ли базовую валидацию
}

// HasPosition возвращает true, если у записи есть валидные координаты
func (r *Record) HasPosition() bool {
	return !isNaN(r.Latitude) && !isNaN(r.Longitude) &&
		r.Latitude >= -90 && r.Latitude <= 90 &&
		r.Longitude >= -180 && r.Longitude <= 180
}

func isNaN(f float64) bool {
	return f != f
}
