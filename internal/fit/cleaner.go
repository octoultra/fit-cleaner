package fit

import "github.com/tormoder/fit"

// CleanNonRecordMessages обнуляет GPS-координаты в Lap/Session,
// если они совпадают с удалёнными записями
func CleanNonRecordMessages(activity *fit.ActivityFile, removed map[int]bool, records []Record) {
	cleanLaps(activity, removed, records)
	cleanSessions(activity, removed, records)
}

func cleanLaps(activity *fit.ActivityFile, removed map[int]bool, records []Record) {
	invalidLat := fit.NewLatitudeInvalid()
	invalidLon := fit.NewLongitudeInvalid()

	for _, lap := range activity.Laps {
		if !lap.StartPositionLat.Invalid() && !lap.StartPositionLong.Invalid() {
			if isPositionInRemoved(lap.StartPositionLat.Degrees(), lap.StartPositionLong.Degrees(), removed, records) {
				lap.StartPositionLat = invalidLat
				lap.StartPositionLong = invalidLon
			}
		}

		if !lap.EndPositionLat.Invalid() && !lap.EndPositionLong.Invalid() {
			if isPositionInRemoved(lap.EndPositionLat.Degrees(), lap.EndPositionLong.Degrees(), removed, records) {
				lap.EndPositionLat = invalidLat
				lap.EndPositionLong = invalidLon
			}
		}
	}
}

func cleanSessions(activity *fit.ActivityFile, removed map[int]bool, records []Record) {
	invalidLat := fit.NewLatitudeInvalid()
	invalidLon := fit.NewLongitudeInvalid()

	for _, session := range activity.Sessions {
		if !session.StartPositionLat.Invalid() && !session.StartPositionLong.Invalid() {
			if isPositionInRemoved(session.StartPositionLat.Degrees(), session.StartPositionLong.Degrees(), removed, records) {
				session.StartPositionLat = invalidLat
				session.StartPositionLong = invalidLon
			}
		}

		if !session.EndPositionLat.Invalid() && !session.EndPositionLong.Invalid() {
			if isPositionInRemoved(session.EndPositionLat.Degrees(), session.EndPositionLong.Degrees(), removed, records) {
				session.EndPositionLat = invalidLat
				session.EndPositionLong = invalidLon
			}
		}
	}
}

func isPositionInRemoved(lat, lon float64, removed map[int]bool, records []Record) bool {
	const epsilon = 0.001 // ~100 метров

	if isNaN(lat) || isNaN(lon) {
		return false
	}

	for idx := range removed {
		if idx >= len(records) {
			continue
		}
		rec := records[idx]
		if !rec.HasPosition() {
			continue
		}
		if Haversine(lat, lon, rec.Latitude, rec.Longitude) < epsilon {
			return true
		}
	}
	return false
}
