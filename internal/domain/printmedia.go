package domain

// PrintMedia counts the prints on the media roll of the printer since it was last replaced.
// It carries JSON tags because the print media store persists it as JSON.
type PrintMedia struct {
	Printed int `json:"printed"`
	// LowAlerted records that the alert about the last prints of the roll went out.
	LowAlerted bool `json:"lowAlerted"`
}
