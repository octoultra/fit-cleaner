package report

import "fmt"

// Report содержит результаты анализа
type Report struct {
	InputFile        string
	TotalRecords     int
	RemovedRecords   int
	Segments         int
	MaxDetectedSpeed float64 // km/h
	MaxGPSJump       float64 // meters
	OutputFile       string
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
