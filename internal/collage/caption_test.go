package collage

import (
	"image/color"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParseHexColor(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		want    color.Color
		wantErr bool
	}{
		{
			name:  "parses a color with hash",
			input: "#ff8000",
			want: color.RGBA{
				R: 255,
				G: 128,
				B: 0,
				A: 255,
			},
		},
		{
			name:  "parses a color without hash",
			input: "0000ff",
			want: color.RGBA{
				B: 255,
				A: 255,
			},
		},
		{
			name:    "rejects a color that is too short",
			input:   "#fff",
			want:    color.Black,
			wantErr: true,
		},
		{
			name:    "rejects a color that is not hex",
			input:   "#zzzzzz",
			want:    color.Black,
			wantErr: true,
		},
		{
			name:    "rejects an empty color",
			input:   "",
			want:    color.Black,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := parseHexColor(tt.input)

			assert.Equal(t, tt.want, got)
			assert.Equal(t, tt.wantErr, err != nil)
		})
	}
}
