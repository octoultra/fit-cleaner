package segment

import "sort"

// Segment — непрерывный диапазон аномальных записей
type Segment struct {
	Start      int
	End        int
	Confidence float64
	Reasons    []string
}

// DetectSegments группирует наблюдения в сегменты
func DetectSegments(observations []Observation, mergeGap int) []Segment {
	if len(observations) == 0 {
		return nil
	}

	// Сортируем по RecordIndex
	sort.Slice(observations, func(i, j int) bool {
		return observations[i].RecordIndex < observations[j].RecordIndex
	})

	var segments []Segment
	var current *Segment

	for _, obs := range observations {
		if current == nil {
			current = &Segment{
				Start:      obs.RecordIndex,
				End:        obs.RecordIndex,
				Confidence: obs.Confidence,
				Reasons:    []string{string(obs.Detector)},
			}
			continue
		}

		// Проверяем, входит ли в текущий сегмент (с учётом mergeGap)
		if obs.RecordIndex <= current.End+1+mergeGap {
			// Расширяем сегмент
			if obs.RecordIndex > current.End {
				current.End = obs.RecordIndex
			}
			current.Confidence += obs.Confidence
			// Добавляем причину, если новая
			found := false
			for _, r := range current.Reasons {
				if r == string(obs.Detector) {
					found = true
					break
				}
			}
			if !found {
				current.Reasons = append(current.Reasons, string(obs.Detector))
			}
		} else {
			// Завершаем текущий сегмент
			segments = append(segments, *current)
			current = &Segment{
				Start:      obs.RecordIndex,
				End:        obs.RecordIndex,
				Confidence: obs.Confidence,
				Reasons:    []string{string(obs.Detector)},
			}
		}
	}

	// Добавляем последний сегмент
	if current != nil {
		segments = append(segments, *current)
	}

	return segments
}

// ShouldRemove определяет, следует ли удалять сегмент
func ShouldRemove(s Segment, minConfidence float64) bool {
	return s.Confidence >= minConfidence
}

// ToRemovedMap создаёт map индексов записей для удаления
func ToRemovedMap(segments []Segment, totalRecords int) map[int]bool {
	removed := make(map[int]bool)
	for _, seg := range segments {
		for i := seg.Start; i <= seg.End && i < totalRecords; i++ {
			removed[i] = true
		}
	}
	return removed
}
