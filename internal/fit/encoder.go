package fit

import (
	"encoding/binary"
	"fmt"
	"os"

	"github.com/tormoder/fit"
)

// EncodeFile пишет новый FIT файл с отфильтрованными записями.
// Модифицирует оригинальный *fit.File напрямую.
func EncodeFile(path string, file *fit.File, removed map[int]bool) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	// Получаем ActivityFile из файла
	activity, err := file.Activity()
	if err != nil {
		return fmt.Errorf("get activity: %w", err)
	}

	// Фильтруем записи: оставляем только не удалённые
	var newRecords []*fit.RecordMsg
	for i, rec := range activity.Records {
		if removed[i] {
			continue
		}
		newRecords = append(newRecords, rec)
	}

	// Заменяем записи в ActivityFile
	activity.Records = newRecords

	// Кодируем файл
	if err := fit.Encode(f, file, binary.LittleEndian); err != nil {
		return fmt.Errorf("encode failed: %w", err)
	}

	return nil
}
