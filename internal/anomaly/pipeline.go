package anomaly

import (
	"github.com/octoultra/fit-cleaner/internal/fit"
	"github.com/octoultra/fit-cleaner/internal/segment"
)

// Pipeline запускает все детекторы и возвращает сегменты для удаления
func Pipeline(records []fit.Record, cfg *Config) []segment.Segment {
	var allObs []segment.Observation

	// Запускаем все детекторы
	detectors := []Detector{
		NewSpeedDetector(),
		NewAccelerationDetector(),
		NewJumpDetector(),
		NewReturnJumpDetector(),
		NewBearingDetector(),
		NewTimestampDetector(),
		NewFreezeDetector(),
		NewDistanceDetector(),
		NewSpeedCompareDetector(),
	}

	for _, d := range detectors {
		obs := d.Detect(records, cfg)
		allObs = append(allObs, obs...)
	}

	// Группируем в сегменты
	segments := segment.DetectSegments(allObs, cfg.SegmentMergeGap)

	// Фильтруем по уверенности
	var result []segment.Segment
	for _, seg := range segments {
		if segment.ShouldRemove(seg, 0.5) { // минимальная уверенность 0.5
			result = append(result, seg)
		}
	}

	return result
}
