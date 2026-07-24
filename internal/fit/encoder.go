package fit

import (
	"encoding/binary"
	"fmt"
	"os"

	"github.com/tormoder/fit"
)

// EncodeFile пишет новый FIT файл с отфильтрованными и пересчитанными записями
func EncodeFile(path string, file *fit.File, removed map[int]bool, records []Record) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	activity, err := file.Activity()
	if err != nil {
		return fmt.Errorf("get activity: %w", err)
	}

	// Фильтруем записи
	var newRecords []*fit.RecordMsg
	var keptIndices []int // индексы оригинальных записей, которые оставили

	for i, rec := range activity.Records {
		if removed[i] {
			continue
		}
		keptIndices = append(keptIndices, i)
		newRecords = append(newRecords, rec)
	}

	// Пересчитываем distance и speed в оставшихся Record'ах
	var calcDist float64
	for j, origIdx := range keptIndices {
		rec := newRecords[j]
		rec.Distance = 0 // сбрасываем, будет пересчитано

		if j == 0 {
			// Первая точка — distance = 0
			rec.GetDistanceScaled() // обновляем внутреннее представление
			// Нужно установить distance = 0
			// В tormoder/fit Distance — uint32 в мм
			zeroDist := uint32(0)
			rec.Distance = zeroDist
			continue
		}

		// Вычисляем расстояние от предыдущей точки
		prevIdx := keptIndices[j-1]
		if records[origIdx].HasPosition() && records[prevIdx].HasPosition() {
			dist := Haversine(records[prevIdx].Latitude, records[prevIdx].Longitude,
				records[origIdx].Latitude, records[origIdx].Longitude)
			calcDist += dist
		}

		// Устанавливаем пересчитанную дистанцию (в мм, uint32)
		distMM := uint32(calcDist * 1000)
		rec.Distance = distMM

		// Вычисляем скорость (в мм/s, uint16)
		dt := records[origIdx].Timestamp.Sub(records[prevIdx].Timestamp).Seconds()
		if dt > 0 {
			instDist := Haversine(records[prevIdx].Latitude, records[prevIdx].Longitude,
				records[origIdx].Latitude, records[origIdx].Longitude)
			instSpeed := instDist / dt
			speedMMS := uint16(instSpeed * 1000)
			rec.Speed = speedMMS
		}
	}

	// Заменяем записи
	activity.Records = newRecords

	// Очищаем Lap/Session координаты (если нужно)
	CleanNonRecordMessages(activity, removed, records)

	// TODO: Пересчитать агрегаты в Lap/Session/Activity

	if err := fit.Encode(f, file, binary.LittleEndian); err != nil {
		return fmt.Errorf("encode failed: %w", err)
	}

	return nil
}
