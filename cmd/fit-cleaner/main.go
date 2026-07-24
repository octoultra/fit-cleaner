package main

import (
	"flag"
	"fmt"
	"log"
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
		jsonReport = flag.Bool("json", false, "Produce JSON report")
		verbose    = flag.Bool("verbose", false, "Print detailed analysis")
		configPath = flag.String("config", "", "Load YAML configuration")
	)
	flag.Parse()

	if *inputPath == "" {
		flag.Usage()
		os.Exit(1)
	}

	out := *outputPath
	if out == "" {
		ext := filepath.Ext(*inputPath)
		base := strings.TrimSuffix(*inputPath, ext)
		out = base + "-clean" + ext
	}

	cfg := config.Default(*profile)
	if *configPath != "" {
		loaded, err := config.Load(*configPath)
		if err != nil {
			log.Fatalf("Failed to load config: %v", err)
		}
		cfg = loaded
	}

	file, records, detectedProfile, err := fit.DecodeFile(*inputPath)
	if err != nil {
		log.Fatalf("Failed to decode FIT file: %v", err)
	}

	if cfg.Profile == config.ProfileAuto && detectedProfile != config.ProfileAuto {
		cfg.Profile = detectedProfile
	}

	anomalyCfg := &anomaly.Config{
		Profile:         cfg.Profile,
		SpeedWarning:    cfg.Speed.Warning,
		SpeedError:      cfg.Speed.Error,
		JumpDistance:    cfg.Jump.Distance,
		SegmentMergeGap: cfg.Segment.MergeGap,
	}

	segments := anomaly.Pipeline(records, anomalyCfg)

	removed := segment.ToRemovedMap(segments, len(records))
	segment.RemoveNoPositionGaps(records, removed, anomaly.MaxBreakSpeed(cfg.Profile))

	maxSpeed, maxJump := computeStats(records)
	removedCount := len(removed)

	rep := &report.Report{
		InputFile:        *inputPath,
		TotalRecords:     len(records),
		RemovedRecords:   removedCount,
		Segments:         len(segments),
		MaxDetectedSpeed: maxSpeed * 3.6,
		MaxGPSJump:       maxJump,
		OutputFile:       out,
	}

	if *jsonReport {
		jsonData, err := rep.ToJSON()
		if err != nil {
			log.Fatalf("Failed to generate JSON report: %v", err)
		}
		fmt.Println(string(jsonData))
		return
	}

	if *verbose {
		rep.Print()
	}

	if *dryRun {
		fmt.Println("Dry run — no output written.")
		return
	}

	if err := fit.EncodeFile(out, file, removed, records); err != nil {
		log.Fatalf("Failed to encode FIT file: %v", err)
	}

	fmt.Printf("Cleaned file written to: %s\n", out)
}

func computeStats(records []fit.Record) (maxSpeed, maxJump float64) {
	for i := 1; i < len(records); i++ {
		if !records[i].Valid || !records[i-1].Valid {
			continue
		}
		if !records[i].HasPosition() || !records[i-1].HasPosition() {
			continue
		}

		dt := records[i].Timestamp.Sub(records[i-1].Timestamp).Seconds()
		if dt <= 0 {
			continue
		}

		dist := fit.Haversine(records[i-1].Latitude, records[i-1].Longitude,
			records[i].Latitude, records[i].Longitude)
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
