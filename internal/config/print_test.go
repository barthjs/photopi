package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/barthjs/photopi/internal/printer"
)

func TestValidatePrint(t *testing.T) {
	t.Parallel()

	t.Run("rejects invalid input", func(t *testing.T) {
		t.Parallel()

		assertRejects(t, []rejection{
			{
				name: "without printer",
				change: func(c *Config) {
					c.Print.Enabled = true
					c.Print.PrinterName = ""
				},
				wantErr: "print.printer_name",
			},
			{
				name: "without layout",
				change: func(c *Config) {
					c.Print.Enabled = true
					c.Print.PrinterName = "p"
					c.Print.Layout = " "
				},
				wantErr: "print.layout",
			},
			{
				name: "paper size with a space",
				change: func(c *Config) {
					c.Print.PaperSize = "w288 h432"
				},
				wantErr: "print.paper_size",
			},
			{
				name: "negative media capacity",
				change: func(c *Config) {
					c.Print.MediaCapacity = -1
				},
				wantErr: "print.media_capacity",
			},
		})
	})

	t.Run("prints on the single queue of the log driver", func(t *testing.T) {
		t.Parallel()

		cfg := testConfig(t)
		cfg.Print.Driver = printer.DriverLog
		cfg.Print.PrinterName = "office"

		err := Validate(&cfg)

		require.NoError(t, err)
		assert.Equal(t, printer.LogQueue, cfg.Print.PrinterName)
	})

	t.Run("ignores disabled printing", func(t *testing.T) {
		t.Parallel()

		cfg := testConfig(t)
		cfg.Print.PrinterName = ""
		cfg.Print.Layout = ""

		err := Validate(&cfg)

		assert.NoError(t, err)
	})
}
