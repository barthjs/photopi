package i18n_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/barthjs/photopi/internal/apitest"
	"github.com/barthjs/photopi/internal/i18n"
)

func TestFormatNumber(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		locale string
		value  any
		want   string
	}{
		{
			name:   "groups German digits",
			locale: "de",
			value:  1234567,
			want:   "1.234.567",
		},
		{
			name:   "uses the English decimal point",
			locale: "en",
			value:  1234.5,
			want:   "1,234.5",
		},
		{
			name:   "follows a regional locale",
			locale: "de-AT",
			value:  1234.5,
			want:   "1\u00a0234,5",
		},
		{
			name:   "falls back to the default locale for an invalid one",
			locale: "not a locale",
			value:  1234.5,
			want:   "1,234.5",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := i18n.FormatNumber(tt.locale, tt.value)

			assert.Equal(t, tt.want, got)
		})
	}
}

func TestFormatDate(t *testing.T) {
	t.Parallel()

	at := apitest.Faker(t).Date().UTC().Truncate(time.Minute)
	tests := []struct {
		name   string
		locale string
		want   string
	}{
		{
			name:   "formats a German date",
			locale: "de",
			want:   at.Format("02.01.2006"),
		},
		{
			name:   "formats the date of a regional locale like its language",
			locale: "de-CH",
			want:   at.Format("02.01.2006"),
		},
		{
			name:   "formats an English date",
			locale: "en",
			want:   at.Format("Jan 2, 2006"),
		},
		{
			name:   "formats the date as ISO for a locale without own pattern",
			locale: "fr",
			want:   at.Format("2006-01-02"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := i18n.FormatDate(tt.locale, at)

			assert.Equal(t, tt.want, got)
		})
	}
}

func TestFormatDateTime(t *testing.T) {
	t.Parallel()

	at := apitest.Faker(t).Date().UTC().Truncate(time.Minute)
	tests := []struct {
		name   string
		locale string
		want   string
	}{
		{
			name:   "formats a German date and time",
			locale: "de",
			want:   at.Format("02.01.2006, 15:04"),
		},
		{
			name:   "formats an English date and time",
			locale: "en",
			want:   at.Format("Jan 2, 2006, 3:04 PM"),
		},
		{
			name:   "formats the date and time as ISO for a locale without own pattern",
			locale: "fr",
			want:   at.Format("2006-01-02 15:04"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := i18n.FormatDateTime(tt.locale, at)

			assert.Equal(t, tt.want, got)
		})
	}

	t.Run("keeps the location of the time", func(t *testing.T) {
		t.Parallel()

		berlin, err := time.LoadLocation("Europe/Berlin")
		require.NoError(t, err)
		day := apitest.Faker(t).Date()
		at := time.Date(day.Year(), day.Month(), day.Day(), 23, 30, 0, 0, time.UTC).In(berlin)

		got := i18n.FormatDateTime("de", at)

		assert.Equal(t, at.Format("02.01.2006, 15:04"), got)
		assert.NotEqual(t, day.Day(), at.Day(), "the time in Berlin is already on the next day")
	})
}

func TestCountryName(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		locale string
		code   string
		want   string
	}{
		{
			name:   "names a country in German",
			locale: "de",
			code:   "FR",
			want:   "Frankreich",
		},
		{
			name:   "names a country in English",
			locale: "en",
			code:   "FR",
			want:   "France",
		},
		{
			name:   "returns an invalid code unchanged",
			locale: "de",
			code:   "France",
			want:   "France",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, i18n.CountryName(tt.locale, tt.code))
		})
	}
}

func TestLocaleFuncs(t *testing.T) {
	t.Parallel()

	t.Run("formats the messages of a catalog for their locale", func(t *testing.T) {
		t.Parallel()

		since := apitest.Faker(t).Date().UTC().Truncate(time.Minute)
		bundle, err := i18n.NewFS(catalogs(map[string]string{
			"en": `{"stats": "{{ number .Total }} items since {{ date .Since }} ({{ datetime .Since }})"}`,
			"de": `{"stats": "{{ number .Total }} Elemente seit {{ date .Since }} ({{ datetime .Since }})"}`,
		}))
		require.NoError(t, err)
		data := map[string]any{
			"Total": 12345.5,
			"Since": since,
		}

		german := bundle.T("de", "stats", data)
		english := bundle.T("en", "stats", data)

		assert.Equal(t, "12.345,5 Elemente seit "+since.Format("02.01.2006")+" ("+since.Format("02.01.2006, 15:04")+")", german)
		assert.Equal(t, "12,345.5 items since "+since.Format("Jan 2, 2006")+" ("+since.Format("Jan 2, 2006, 3:04 PM")+")", english)
	})
}
