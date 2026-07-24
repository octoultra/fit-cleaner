package anomaly

import (
	"github.com/octoultra/fit-cleaner/internal/config"
	"github.com/octoultra/fit-cleaner/internal/fit"
	"github.com/octoultra/fit-cleaner/internal/segment"
)

type Detector interface {
	Detect(records []fit.Record, cfg *Config) []segment.Observation
}

type Config struct {
	Profile         config.Profile
	SpeedWarning    float64
	SpeedError      float64
	JumpDistance    float64
	SegmentMergeGap int
}
