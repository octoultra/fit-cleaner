package anomaly

import (
	"github.com/octoultra/fit-cleaner/internal/config"
	"github.com/octoultra/fit-cleaner/internal/fit"
	"github.com/octoultra/fit-cleaner/internal/segment"
)

// Detector — интерфейс для всех детекторов аномалий
type Detector interface {
	// Detect анализирует записи и возвращает наблюдения
	// Каждый детектор НЕ удаляет записи — только сообщает о подозрениях
	Detect(records []fit.Record, cfg *Config) []segment.Observation
}

// Config — конфигурация для детекторов (подмножество основного конфига)
type Config struct {
	Profile         config.Profile
	SpeedWarning    float64
	SpeedError      float64
	JumpDistance    float64
	SegmentMergeGap int
}
