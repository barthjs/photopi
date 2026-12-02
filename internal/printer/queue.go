package printer

// Queue is one queue of the print system.
type Queue struct {
	Name   string
	Status QueueStatus
}

// QueueStatus is the state of a queue.
type QueueStatus string

const (
	QueueIdle     QueueStatus = "idle"
	QueuePrinting QueueStatus = "printing"
	// QueueStopped is a queue that keeps its jobs until it is resumed.
	QueueStopped QueueStatus = "stopped"
	// QueueHolding is an enabled queue that holds new jobs instead of printing them.
	QueueHolding QueueStatus = "holding"
)

// QueueState is the state of a queue with what its driver reports about the printer.
type QueueState struct {
	Status QueueStatus
	// Accepting is false while the queue rejects new jobs.
	Accepting bool
	// Reasons are the IPP printer-state-reasons, such as media-empty-error.
	Reasons []string
	Markers []Marker
}

// Ready reports whether the queue prints new jobs.
func (s QueueState) Ready() bool {
	return s.Accepting && (s.Status == QueueIdle || s.Status == QueuePrinting)
}

// Marker is a supply of the printer with the share left of it.
type Marker struct {
	Name string
	// Level is the share left in percent, negative if the printer does not report it.
	Level int
}

// PaperSize is one page size the driver of a queue offers.
type PaperSize struct {
	// Name is the page size the driver expects, such as w288h432.
	Name string
	// WidthMM and HeightMM are 0 if the name does not reveal the size.
	WidthMM  float64
	HeightMM float64
	// Default marks the size the queue prints on without a paper size.
	Default bool
}

// SubmitOptions are the settings of one job.
type SubmitOptions struct {
	// PaperSize is a page size the driver offers, empty for the default of the queue.
	PaperSize string
	// Fill scales the document until it covers the paper, cutting off what reaches beyond it.
	Fill bool
}
