package segment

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
