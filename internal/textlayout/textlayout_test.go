package textlayout_test

import (
	"encoding/json/v2"
	"os"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/barthjs/photopi/internal/textlayout"
)

// sharedCases are the cases shared with the browser preview, whose tests read the same file.
type sharedCases struct {
	CharWidth float64      `json:"charWidth"`
	Cases     []sharedCase `json:"cases"`
}

// sharedCase is one text laid out with its options and the expected result.
type sharedCase struct {
	Name    string `json:"name"`
	Text    string `json:"text"`
	Options struct {
		Width       float64 `json:"width"`
		Height      float64 `json:"height"`
		FontSize    float64 `json:"fontSize"`
		LineHeight  float64 `json:"lineHeight"`
		Ascent      float64 `json:"ascent"`
		Descent     float64 `json:"descent"`
		Fit         bool    `json:"fit"`
		MinFontSize float64 `json:"minFontSize"`
		FitStep     float64 `json:"fitStep"`
		AlignY      string  `json:"alignY"`
	} `json:"options"`
	Expected struct {
		Lines     []string  `json:"lines"`
		Widths    []float64 `json:"widths"`
		Baselines []float64 `json:"baselines"`
		FontSize  float64   `json:"fontSize"`
		Fits      bool      `json:"fits"`
	} `json:"expected"`
}

var alignments = map[string]textlayout.AlignY{
	"top":    textlayout.AlignTop,
	"middle": textlayout.AlignMiddle,
	"bottom": textlayout.AlignBottom,
}

func TestLayout(t *testing.T) {
	t.Parallel()

	data, err := os.ReadFile("../../web/src/lib/editor/textLayoutCases.json")
	require.NoError(t, err)
	var shared sharedCases
	require.NoError(t, json.Unmarshal(data, &shared))

	// Every character has the same width, so the expected lines can be counted by hand
	measure := func(text string) float64 {
		return float64(utf8.RuneCountInString(text)) * shared.CharWidth
	}

	for _, tc := range shared.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			t.Parallel()
			alignY, ok := alignments[tc.Options.AlignY]
			require.True(t, ok)

			result := textlayout.Layout(tc.Text, textlayout.Options{
				Width:       tc.Options.Width,
				Height:      tc.Options.Height,
				FontSize:    tc.Options.FontSize,
				LineHeight:  tc.Options.LineHeight,
				Ascent:      tc.Options.Ascent,
				Descent:     tc.Options.Descent,
				Fit:         tc.Options.Fit,
				MinFontSize: tc.Options.MinFontSize,
				FitStep:     tc.Options.FitStep,
				AlignY:      alignY,
			}, measure)

			texts := make([]string, 0, len(result.Lines))
			widths := make([]float64, 0, len(result.Lines))
			baselines := make([]float64, 0, len(result.Lines))
			for _, line := range result.Lines {
				texts = append(texts, line.Text)
				widths = append(widths, line.Width)
				baselines = append(baselines, line.Baseline)
			}
			assert.Equal(t, tc.Expected.Lines, texts)
			assert.InDeltaSlice(t, tc.Expected.Widths, widths, 1e-9)
			assert.InDeltaSlice(t, tc.Expected.Baselines, baselines, 1e-9)
			assert.InDelta(t, tc.Expected.FontSize, result.FontSize, 1e-9)
			assert.Equal(t, tc.Expected.Fits, result.Fits)
		})
	}
}
