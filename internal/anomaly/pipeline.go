package anomaly

import (
	"github.com/octoultra/fit-cleaner/internal/config"
	"github.com/octoultra/fit-cleaner/internal/fit"
	"github.com/octoultra/fit-cleaner/internal/segment"
)

// MaxBreakSpeed возвращает максимальную правдоподобную устойчивую скорость
// для профиля — используется как граница "разрыва" трека: любое смещение,
// требующее скорости выше этой, не может быть объяснено непрерывным
// движением, сколько бы времени ни прошло.
func MaxBreakSpeed(profile config.Profile) float64 {
	switch profile {
	case config.ProfileRun:
		return 5.0
	case config.ProfileRide:
		return 10.0
	case config.ProfileWalk:
		return 2.0
	default:
		return 5.0
	}
}

// Pipeline запускает все детекторы, расширяет сегменты и возвращает финальные сегменты для удаления
func Pipeline(records []fit.Record, cfg *Config) []segment.Segment {
	// Сначала вычисляем дистанции и скорости по координатам
	fit.CalculateDistancesAndSpeed(records)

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
	}

	for _, d := range detectors {
		obs := d.Detect(records, cfg)
		allObs = append(allObs, obs...)
	}

	// Группируем в сегменты
	segments := segment.DetectSegments(allObs, cfg.SegmentMergeGap)

	// Фильтруем по уверенности
	var confirmed []segment.Segment
	for _, seg := range segments {
		if segment.ShouldRemove(seg, 0.5) {
			confirmed = append(confirmed, seg)
		}
	}

	// Расширяем сегменты, чтобы разорвать трек
	expanded := segment.ExpandToBreak(records, confirmed, MaxBreakSpeed(cfg.Profile))
	return expanded
}
