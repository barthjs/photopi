package config

import (
	"strings"

	"github.com/barthjs/photopi/internal/config/structconf"
	"github.com/barthjs/photopi/internal/printer"
)

// maxMediaCapacity bounds the prints per roll, far above the largest media of photo printers.
const maxMediaCapacity = 10000

// PrintConfig holds the print settings.
type PrintConfig struct {
	Driver        printer.Driver `mapstructure:"driver" json:"driver" default:"cups" values:"cups,log" usage:"Print system, log writes every print job to the log instead of printing it"`
	Enabled       bool           `mapstructure:"enabled" json:"enabled" default:"false" usage:"Offer guests a button that prints the composed layout of their run"`
	PrinterName   string         `mapstructure:"printer_name" json:"printerName" usage:"Queue of the print system as listed by lpstat -p, required when printing through CUPS, always log for the log driver"`
	Layout        string         `mapstructure:"layout" json:"layout" usage:"Name of the print layout that composes the print and share collages, required when printing is enabled"`
	PaperSize     string         `mapstructure:"paper_size" json:"paperSize" usage:"PageSize of the printer driver as listed by lpoptions -l, such as w288h432, empty for the default of the queue"`
	MediaCapacity int            `mapstructure:"media_capacity" json:"mediaCapacity" default:"0" usage:"Prints per media roll, counts the prints left until the next roll change, 0 turns the count off"`
}

// validatePrint normalizes and checks the print settings. They only apply when printing is enabled.
func validatePrint(cfg *PrintConfig) error {
	var p structconf.Problems

	// The log driver has a single queue, so there is no printer to choose
	if cfg.Driver == printer.DriverLog {
		cfg.PrinterName = printer.LogQueue
	}

	cfg.PaperSize = strings.TrimSpace(cfg.PaperSize)
	if len(cfg.PaperSize) > maxShortText {
		p.Addf("print.paper_size must be at most %d characters", maxShortText)
	}
	if strings.ContainsFunc(cfg.PaperSize, isSpaceOrControl) {
		p.Addf("print.paper_size must not contain spaces, got %q", cfg.PaperSize)
	}

	if cfg.MediaCapacity < 0 || cfg.MediaCapacity > maxMediaCapacity {
		p.Addf("print.media_capacity must be between 0 and %d, got %d", maxMediaCapacity, cfg.MediaCapacity)
	}

	if !cfg.Enabled {
		return p.Err()
	}

	if cfg.PrinterName == "" {
		p.Addf("print.printer_name is required when print.enabled is true")
	}

	cfg.Layout = strings.TrimSpace(cfg.Layout)
	if cfg.Layout == "" {
		p.Addf("print.layout is required when print.enabled is true")
	}
	if len(cfg.Layout) > maxShortText {
		p.Addf("print.layout must be at most %d characters", maxShortText)
	}

	return p.Err()
}

// isSpaceOrControl reports whether r cannot appear in a single option value of a CUPS command.
func isSpaceOrControl(r rune) bool {
	return r <= ' ' || r == 0x7f
}
