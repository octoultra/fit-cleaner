package fit

import (
	"fmt"
	"math"
	"os"

	"github.com/octoultra/fit-cleaner/internal/config"
	"github.com/tormoder/fit"
)

// DecodeFile читает FIT файл и возвращает:
// - *fit.File (для последующей записи)
// - извлечённые записи
// - обнаруженный профиль активности
func DecodeFile(path string) (*fit.File, []Record, config.Profile, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, "", err
	}
	defer f.Close()

	file, err := fit.Decode(f)
	if err != nil {
		return nil, nil, "", fmt.Errorf("decode fit: %w", err)
	}

	activity, err := file.Activity()
	if err != nil {
		return nil, nil, "", fmt.Errorf("not an activity file: %w", err)
	}

	profile := detectProfile(activity)

	var records []Record

	for i, rec := range activity.Records {
		record := Record{
			Index: i,
		}

		// Timestamp — time.Time
		if !rec.Timestamp.IsZero() {
			record.Timestamp = rec.Timestamp
		}

		// Position — Latitude/Longitude это структуры с методом Invalid()
		if !rec.PositionLat.Invalid() {
			record.Latitude = rec.PositionLat.Degrees()
		} else {
			record.Latitude = math.NaN()
		}

		if !rec.PositionLong.Invalid() {
			record.Longitude = rec.PositionLong.Degrees()
		} else {
			record.Longitude = math.NaN()
		}

		// Altitude — используем GetAltitudeScaled()
		alt := rec.GetAltitudeScaled()
		if !math.IsNaN(alt) {
			record.Altitude = alt
		}

		// Distance — используем GetDistanceScaled()
		dist := rec.GetDistanceScaled()
		if !math.IsNaN(dist) {
			record.Distance = dist
		}

		// Speed — используем GetSpeedScaled() (возвращает м/с)
		spd := rec.GetSpeedScaled()
		if !math.IsNaN(spd) {
			record.Speed = spd
		}

		// Heart rate — uint8, проверяем на invalid значение (0xFF)
		if rec.HeartRate != 0xFF {
			record.HeartRate = rec.HeartRate
		}

		// Cadence — uint8, проверяем на invalid
		if rec.Cadence != 0xFF {
			record.Cadence = rec.Cadence
		}

		// Power — uint16, проверяем на invalid (0xFFFF)
		if rec.Power != 0xFFFF {
			record.Power = rec.Power
		}

		// Базовая валидация
		record.Valid = validateRecord(record)

		records = append(records, record)
	}

	return file, records, profile, nil
}

func validateRecord(r Record) bool {
	// Проверка timestamp
	if r.Timestamp.IsZero() {
		return false
	}

	// Проверка координат
	if !isNaN(r.Latitude) && (r.Latitude < -90 || r.Latitude > 90) {
		return false
	}
	if !isNaN(r.Longitude) && (r.Longitude < -180 || r.Longitude > 180) {
		return false
	}

	return true
}

func detectProfile(activity *fit.ActivityFile) config.Profile {
	// Проверяем Sessions
	for _, session := range activity.Sessions {
		switch session.Sport {
		case fit.SportRunning:
			return config.ProfileRun
		case fit.SportCycling:
			return config.ProfileRide
		case fit.SportWalking:
			return config.ProfileWalk
		}
	}

	// Проверяем Laps
	for _, lap := range activity.Laps {
		switch lap.Sport {
		case fit.SportRunning:
			return config.ProfileRun
		case fit.SportCycling:
			return config.ProfileRide
		case fit.SportWalking:
			return config.ProfileWalk
		}
	}

	return config.ProfileAuto
}
