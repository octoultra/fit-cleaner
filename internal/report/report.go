package report

import (
	"encoding/json"
	"fmt"
)

type Report struct {
	InputFile        string  `json:"input"`
	TotalRecords     int     `json:"total_records"`
	RemovedRecords   int     `json:"removed_records"`
	Segments         int     `json:"segments"`
	MaxDetectedSpeed float64 `json:"max_detected_speed_kmh"` // km/h
	MaxGPSJump       float64 `json:"max_gps_jump_m"`         // meters
	OutputFile       string  `json:"output"`
}

func (r *Report) Print() {
	fmt.Printf("Input:\n    %s\n\n", r.InputFile)
	fmt.Printf("Records:\n    %d\n\n", r.TotalRecords)
	fmt.Printf("Removed:\n    %d\n\n", r.RemovedRecords)
	fmt.Printf("Segments:\n    %d\n\n", r.Segments)
	fmt.Printf("Maximum detected speed:\n    %.0f km/h\n\n", r.MaxDetectedSpeed)
	fmt.Printf("Maximum GPS jump:\n    %.0f m\n\n", r.MaxGPSJump)
	fmt.Printf("Output:\n    %s\n", r.OutputFile)
}

func (r *Report) ToJSON() ([]byte, error) {
	return json.MarshalIndent(r, "", "  ")
}
