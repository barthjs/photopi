package api

import (
	"net/url"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/barthjs/photopi/internal/apitest"
)

func TestQueryPageParams(t *testing.T) {
	t.Parallel()

	t.Run("falls back to the default limit and the first item", func(t *testing.T) {
		t.Parallel()
		defaultLimit := apitest.Faker(t).IntRange(1, 100)

		limit, offset, err := queryPageParams(url.Values{}, defaultLimit, 100)

		require.NoError(t, err)
		assert.Equal(t, defaultLimit, limit)
		assert.Equal(t, 0, offset)
	})

	t.Run("caps the limit", func(t *testing.T) {
		t.Parallel()
		maxLimit := apitest.Faker(t).IntRange(1, 100)
		values := url.Values{
			"page[limit]": {strconv.Itoa(maxLimit + 1)},
		}

		limit, _, err := queryPageParams(values, 1, maxLimit)

		require.NoError(t, err)
		assert.Equal(t, maxLimit, limit)
	})

	f := apitest.Faker(t)
	tests := []struct {
		name string
		key  string
		raw  string
	}{
		{
			name: "rejects a malformed page limit",
			key:  "page[limit]",
			raw:  f.LetterN(8),
		},
		{
			name: "rejects a page limit of zero",
			key:  "page[limit]",
			raw:  "0",
		},
		{
			name: "rejects a malformed page offset",
			key:  "page[offset]",
			raw:  f.LetterN(8),
		},
		{
			name: "rejects a negative page offset",
			key:  "page[offset]",
			raw:  strconv.Itoa(-f.IntRange(1, 1000)),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, _, err := queryPageParams(url.Values{
				tt.key: {tt.raw},
			}, 10, 100)

			assert.EqualError(t, err, "invalid query parameter "+tt.key)
		})
	}
}
