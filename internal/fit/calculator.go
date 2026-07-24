package fit

import "math"

// CalculateDistancesAndSpeed вычисляет дистанцию и скорость по координатам
func CalculateDistancesAndSpeed(records []Record) {
	var totalDist float64

	for i := range records {
		if i == 0 || !records[i].Valid || !records[i].HasPosition() ||
			!records[i-1].Valid || !records[i-1].HasPosition() {
			records[i].CalcDistance = totalDist
			continue
		}

		dt := records[i].Timestamp.Sub(records[i-1].Timestamp).Seconds()
		if dt <= 0 {
			records[i].CalcDistance = totalDist
			continue
		}

		dist := Haversine(records[i-1].Latitude, records[i-1].Longitude,
			records[i].Latitude, records[i].Longitude)

		totalDist += dist
		records[i].CalcDistance = totalDist
		records[i].CalcSpeed = dist / dt
	}
}

// Haversine вычисляет расстояние между двумя точками в метрах
func Haversine(lat1, lon1, lat2, lon2 float64) float64 {
	const R = 6371000
	toRad := math.Pi / 180
	φ1 := lat1 * toRad
	φ2 := lat2 * toRad
	Δφ := (lat2 - lat1) * toRad
	Δλ := (lon2 - lon1) * toRad
	a := math.Sin(Δφ/2)*math.Sin(Δφ/2) + math.Cos(φ1)*math.Cos(φ2)*math.Sin(Δλ/2)*math.Sin(Δλ/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return R * c
}
