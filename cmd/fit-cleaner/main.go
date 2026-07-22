package main

import (
	"flag"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/octoultra/fit-cleaner/internal/anomaly"
	"github.com/octoultra/fit-cleaner/internal/config"
	"github.com/octoultra/fit-cleaner/internal/fit"
	"github.com/octoultra/fit-cleaner/internal/report"
	"github.com/octoultra/fit-cleaner/internal/segment"
)

func main() {
	var (
		inputPath  = flag.String("i", "", "Input FIT file (required)")
		outputPath = flag.String("o", "", "Output FIT file (default: <input>-clean.fit)")
		profile    = flag.String("profile", "auto", "Profile: auto, run, ride, walk")
		dryRun     = flag.Bool("dry-run", false, "Analyze without writing output")
		//jsonReport = flag.Bool("json", false, "Produce JSON report")
		verbose    = flag.Bool("verbose", false, "Print detailed analysis")
		configPath = flag.String("config", "", "Load YAML configuration")
	)
	flag.Parse()

	if *inputPath == "" {
		flag.Usage()
		os.Exit(1)
	}

	// Определяем выходной файл
	out := *outputPath
	if out == "" {
		ext := filepath.Ext(*inputPath)
		base := strings.TrimSuffix(*inputPath, ext)
		out = base + "-clean" + ext
	}

	// Загружаем конфигурацию
	cfg := config.Default(*profile)
	if *configPath != "" {
		loaded, err := config.Load(*configPath)
		if err != nil {
			log.Fatalf("Failed to load config: %v", err)
		}
		cfg = loaded
	}

	// Декодируем FIT файл
	file, records, detectedProfile, err := fit.DecodeFile(*inputPath)
	if err != nil {
		log.Fatalf("Failed to decode FIT file: %v", err)
	}

	// Если профиль auto, используем detected
	if cfg.Profile == config.ProfileAuto && detectedProfile != config.ProfileAuto {
		cfg.Profile = detectedProfile
	}

	// Создаём конфиг для детекторов
	anomalyCfg := &anomaly.Config{
		Profile:         cfg.Profile,
		SpeedWarning:    cfg.Speed.Warning,
		SpeedError:      cfg.Speed.Error,
		JumpDistance:    cfg.Jump.Distance,
		SegmentMergeGap: cfg.Segment.MergeGap,
	}

	// Запускаем пайплайн детекции
	segments := anomaly.Pipeline(records, anomalyCfg)

	// Создаём map удалённых записей
	removed := segment.ToRemovedMap(segments, len(records))

	// Считаем максимальную скорость и скачок (для отчёта)
	maxSpeed, maxJump := computeStats(records)

	// Формируем отчёт
	rep := &report.Report{
		InputFile:        *inputPath,
		TotalRecords:     len(records),
		RemovedRecords:   len(removed),
		Segments:         len(segments),
		MaxDetectedSpeed: maxSpeed * 3.6, // m/s -> km/h
		MaxGPSJump:       maxJump,
		OutputFile:       out,
	}

	if *verbose {
		rep.Print()
	}

	if *dryRun {
		fmt.Println("Dry run — no output written.")
		return
	}

	// Записываем результат
	if err := fit.EncodeFile(out, file, removed); err != nil {
		log.Fatalf("Failed to encode FIT file: %v", err)
	}

	fmt.Printf("Cleaned file written to: %s\n", out)
}

func computeStats(records []fit.Record) (maxSpeed, maxJump float64) {
	for i := 1; i < len(records); i++ {
		prev := records[i-1]
		curr := records[i]

		if !prev.Valid || !curr.Valid {
			continue
		}
		if !prev.HasPosition() || !curr.HasPosition() {
			continue
		}

		dt := curr.Timestamp.Sub(prev.Timestamp).Seconds()
		if dt <= 0 {
			continue
		}

		dist := haversine(prev.Latitude, prev.Longitude, curr.Latitude, curr.Longitude)
		speed := dist / dt

		if speed > maxSpeed {
			maxSpeed = speed
		}
		if dist > maxJump {
			maxJump = dist
		}
	}
	return
}

func haversine(lat1, lon1, lat2, lon2 float64) float64 {
	const R = 6371000
	toRad := math.Pi / 180
	φ1 := lat1 * toRad
	φ2 := lat2 * toRad
	Δφ := (lat2 - lat1) * toRad
	Δλ := (lon2 - lon1) * toRad
	a := math.Sin(Δφ/2)*math.Sin(Δφ/2) + math.Cos(φ1)*math.Cos(φ2)*math.Sin(Δλ/2)*math.Sin(Δλ/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return R * c
}

func sin(x float64) float64      { return math.Sin(x) }
func cos(x float64) float64      { return math.Cos(x) }
func sqrt(x float64) float64     { return math.Sqrt(x) }
func atan2(y, x float64) float64 { return math.Atan2(y, x) }
