package segment

import (
	"sort"

	"github.com/octoultra/fit-cleaner/internal/fit"
)

// Severity уровень серьёзности
type Severity int

const (
	SeverityWarning Severity = iota
	SeverityError
)

// DetectorType тип детектора
type DetectorType string

const (
	DetectorSpeed        DetectorType = "speed"
	DetectorAcceleration DetectorType = "acceleration"
	DetectorJump         DetectorType = "jump"
	DetectorReturnJump   DetectorType = "return_jump"
	DetectorBearing      DetectorType = "bearing"
	DetectorTimestamp    DetectorType = "timestamp"
	DetectorFreeze       DetectorType = "freeze"
	DetectorDistance     DetectorType = "distance"
	DetectorSpeedCompare DetectorType = "speed_compare"
)

// Observation — наблюдение детектора
type Observation struct {
	RecordIndex int
	Detector    DetectorType
	Severity    Severity
	Confidence  float64
	Message     string
}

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

		if obs.RecordIndex <= current.End+1+mergeGap {
			if obs.RecordIndex > current.End {
				current.End = obs.RecordIndex
			}
			current.Confidence += obs.Confidence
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
			segments = append(segments, *current)
			current = &Segment{
				Start:      obs.RecordIndex,
				End:        obs.RecordIndex,
				Confidence: obs.Confidence,
				Reasons:    []string{string(obs.Detector)},
			}
		}
	}

	if current != nil {
		segments = append(segments, *current)
	}

	return segments
}

// ExpandToBreak проверяет разрывы между сегментами и расширяет их при необходимости
func ExpandToBreak(records []fit.Record, segments []Segment, maxBreakSpeed float64) []Segment {
	if len(segments) == 0 {
		return segments
	}

	removed := ToRemovedMap(segments, len(records))

	var result []Segment
	for _, seg := range segments {
		expanded := seg

		// Пытаемся расширить влево
		for expanded.Start > 0 {
			left := expanded.Start - 1
			if removed[left] {
				expanded.Start--
				continue
			}

			prevGood := -1
			for i := left - 1; i >= 0; i-- {
				if !removed[i] && records[i].Valid && records[i].HasPosition() {
					prevGood = i
					break
				}
			}

			if prevGood < 0 {
				break
			}

			dt := records[left].Timestamp.Sub(records[prevGood].Timestamp).Seconds()
			if dt <= 0 {
				break
			}

			dist := fit.Haversine(records[prevGood].Latitude, records[prevGood].Longitude,
				records[left].Latitude, records[left].Longitude)
			speed := dist / dt

			if speed > maxBreakSpeed {
				expanded.Start = left
				removed[left] = true
			} else {
				break
			}
		}

		// Пытаемся расширить вправо
		for expanded.End < len(records)-1 {
			right := expanded.End + 1
			if removed[right] {
				expanded.End++
				continue
			}

			nextGood := -1
			for i := right + 1; i < len(records); i++ {
				if !removed[i] && records[i].Valid && records[i].HasPosition() {
					nextGood = i
					break
				}
			}

			if nextGood < 0 {
				break
			}

			dt := records[nextGood].Timestamp.Sub(records[right].Timestamp).Seconds()
			if dt <= 0 {
				break
			}

			dist := fit.Haversine(records[right].Latitude, records[right].Longitude,
				records[nextGood].Latitude, records[nextGood].Longitude)
			speed := dist / dt

			if speed > maxBreakSpeed {
				expanded.End = right
				removed[right] = true
			} else {
				break
			}
		}

		result = append(result, expanded)
	}

	return result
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

// RemoveNoPositionGaps разбивает трек на "согласованные" отрезки — участки,
// где каждый переход между good-точками (в том числе через разрывы без
// позиции) физически правдоподобен — и оставляет только самый длинный из
// них. Два несогласующихся между собой отрезка не могут быть одновременно
// достоверными: если просто удалить записи без позиции и оставить обе
// стороны разрыва, трек "сшивается" прямой линией через весь разрыв в
// неверную точку. Оставлять более короткий/подозрительный отрезок рядом с
// длинным, самосогласованным — то же самое, только частично; поэтому
// оставляем большего "победителя" целиком, а остальное удаляем.
func RemoveNoPositionGaps(records []fit.Record, removed map[int]bool, maxBreakSpeed float64) {
	var good []int
	for i := range records {
		if !removed[i] && records[i].Valid && records[i].HasPosition() {
			good = append(good, i)
		}
	}
	if len(good) == 0 {
		return
	}

	// Разбиваем good-точки на отрезки по границам, где переход к следующей
	// точке недостижим по расстоянию/времени.
	var runs [][]int
	current := []int{good[0]}
	for i := 1; i < len(good); i++ {
		prev, idx := good[i-1], good[i]

		reconcilable := true
		if idx-prev > 1 {
			dist := fit.Haversine(records[prev].Latitude, records[prev].Longitude,
				records[idx].Latitude, records[idx].Longitude)
			if dist > 200 {
				dt := records[idx].Timestamp.Sub(records[prev].Timestamp).Seconds()
				if dt <= 0 || maxBreakSpeed <= 0 || dist/dt > maxBreakSpeed {
					reconcilable = false
				}
			}
		}

		if reconcilable {
			current = append(current, idx)
		} else {
			runs = append(runs, current)
			current = []int{idx}
		}
	}
	runs = append(runs, current)

	best := 0
	for i, r := range runs {
		if len(r) > len(runs[best]) {
			best = i
		}
	}
	keepStart, keepEnd := runs[best][0], runs[best][len(runs[best])-1]

	for i := range records {
		if i < keepStart || i > keepEnd {
			removed[i] = true
			continue
		}
		// Внутри выбранного отрезка всё ещё нужно убрать записи без
		// позиции, оставшиеся между "хорошими" точками (короткие разрывы).
		if !records[i].Valid || !records[i].HasPosition() {
			removed[i] = true
		}
	}
}
