package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Profile string

const (
	ProfileAuto Profile = "auto"
	ProfileRun  Profile = "run"
	ProfileRide Profile = "ride"
	ProfileWalk Profile = "walk"
)

type SpeedThresholds struct {
	Warning float64 `yaml:"warning"`
	Error   float64 `yaml:"error"`
}

type JumpConfig struct {
	Distance float64 `yaml:"distance"` // метры
}

type SegmentConfig struct {
	MergeGap int `yaml:"merge_gap"` // максимальный разрыв между аномалиями для слияния
}

type ReportConfig struct {
	JSON bool `yaml:"json"`
}

type Config struct {
	Profile Profile         `yaml:"profile"`
	Speed   SpeedThresholds `yaml:"speed"`
	Jump    JumpConfig      `yaml:"jump"`
	Segment SegmentConfig   `yaml:"segment"`
	Report  ReportConfig    `yaml:"report"`
}

func Default(profile string) *Config {
	p := Profile(profile)
	if p == "" {
		p = ProfileAuto
	}

	cfg := &Config{
		Profile: p,
		Segment: SegmentConfig{MergeGap: 3},
		Report:  ReportConfig{JSON: false},
	}

	switch p {
	case ProfileRun, ProfileAuto:
		cfg.Speed = SpeedThresholds{Warning: 8, Error: 12}
		cfg.Jump = JumpConfig{Distance: 120}
	case ProfileRide:
		cfg.Speed = SpeedThresholds{Warning: 20, Error: 35}
		cfg.Jump = JumpConfig{Distance: 200}
	case ProfileWalk:
		cfg.Speed = SpeedThresholds{Warning: 3, Error: 5}
		cfg.Jump = JumpConfig{Distance: 80}
	}

	return cfg
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	// Применяем дефолты для неуказанных полей
	defaults := Default(string(cfg.Profile))
	if cfg.Speed.Warning == 0 {
		cfg.Speed.Warning = defaults.Speed.Warning
	}
	if cfg.Speed.Error == 0 {
		cfg.Speed.Error = defaults.Speed.Error
	}
	if cfg.Jump.Distance == 0 {
		cfg.Jump.Distance = defaults.Jump.Distance
	}
	if cfg.Segment.MergeGap == 0 {
		cfg.Segment.MergeGap = defaults.Segment.MergeGap
	}

	return &cfg, nil
}

func (c *Config) Validate() error {
	switch c.Profile {
	case ProfileAuto, ProfileRun, ProfileRide, ProfileWalk:
		return nil
	default:
		return fmt.Errorf("invalid profile: %s", c.Profile)
	}
}
