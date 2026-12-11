package api_test

import (
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"

	"github.com/barthjs/photopi/internal/api"
	"github.com/barthjs/photopi/internal/apitest"
	"github.com/barthjs/photopi/internal/media"
)

// systemFontCount is the number of fonts of the operating system of the harness, Go in its regular and bold style.
const systemFontCount = 2

func TestFontAccess(t *testing.T) {
	t.Parallel()

	testAccess(t, []accessRoute{
		{
			method: http.MethodGet,
			path:   "/api/fonts",
			statuses: map[*clientKind]int{
				clientGuest: http.StatusUnauthorized,
				clientAdmin: http.StatusOK,
			},
		},
		{
			method: http.MethodGet,
			path:   "/api/fonts/{name}",
			arrange: func(*harness) (string, any) {
				return fontPath(harnessFont), nil
			},
			statuses: map[*clientKind]int{
				clientGuest: http.StatusUnauthorized,
				clientAdmin: http.StatusOK,
			},
		},
		{
			method: http.MethodPost,
			path:   "/api/fonts",
			arrange: func(h *harness) (string, any) {
				return "/api/fonts", newUpload(h.Faker, "ttf", goregular.TTF)
			},
			statuses: map[*clientKind]int{
				clientGuest: http.StatusUnauthorized,
				clientAdmin: http.StatusCreated,
			},
		},
		{
			method: http.MethodDelete,
			path:   "/api/fonts/{name}",
			arrange: func(h *harness) (string, any) {
				created := h.asAdmin().POST("/api/fonts", newUpload(h.Faker, "ttf", goregular.TTF)).AssertCreated().Decode[api.FontResponse]()
				return fontPath(created.Name), nil
			},
			statuses: map[*clientKind]int{
				clientGuest: http.StatusUnauthorized,
				clientAdmin: http.StatusNoContent,
			},
		},
	})
}

func TestFontListHandler(t *testing.T) {
	t.Parallel()

	t.Run("returns the fonts of the operating system followed by the uploaded ones", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t)
		client := h.asAdmin()
		created := client.POST("/api/fonts", newUpload(h.Faker, "ttf", gobold.TTF)).AssertCreated().Decode[api.FontResponse]()

		fonts := client.GET("/api/fonts").AssertOK().Decode[[]api.FontResponse]()

		require.Len(t, fonts, systemFontCount+1)
		assert.Equal(t, "system:Go-Bold", fonts[0].Name)
		assert.True(t, fonts[0].System)
		assert.Equal(t, "Go", fonts[0].Family)
		assert.Equal(t, harnessFont, fonts[1].Name)
		assert.True(t, fonts[1].Default, "the regular style is the default without a common family")
		assert.False(t, fonts[0].Default)
		assert.Positive(t, fonts[1].Ascent)
		assert.Positive(t, fonts[1].Descent)
		assert.Equal(t, created, fonts[systemFontCount])
		assert.False(t, created.System)
		assert.Equal(t, "Bold", created.Style, "the style is read from the file")
	})

	t.Run("lists the fonts that come with the application among those of the operating system", func(t *testing.T) {
		t.Parallel()
		fontDir := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(fontDir, "GoRegular.ttf"), goregular.TTF, 0o600))
		h := newHarness(t, func(h *harness) {
			h.Deps.BundledFonts = fstest.MapFS{
				"nested/GoBold.ttf": {
					Data: gobold.TTF,
				},
				"GoRegular.ttf": {
					Data: goregular.TTF,
				},
			}
			h.Deps.SystemFontDirs = []string{fontDir}
		})
		client := h.asAdmin()

		fonts := client.GET("/api/fonts").AssertOK().Decode[[]api.FontResponse]()

		require.Len(t, fonts, 2, "a font of the operating system with the same name is listed once")
		assert.Equal(t, "system:Go-Bold", fonts[0].Name)
		assert.True(t, fonts[0].System)
		assert.Equal(t, gobold.TTF, client.GET(fontPath("system:Go-Bold")).AssertOK().Body)
	})

	t.Run("lists the copy of a system font the system lacks under the name of the system font", func(t *testing.T) {
		t.Parallel()
		fontDir := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(fontDir, "GoRegular.ttf"), goregular.TTF, 0o600))
		h := newHarness(t, func(h *harness) { h.Deps.SystemFontDirs = []string{fontDir} })
		client := h.asAdmin()
		upload := newUpload(h.Faker, "ttf", gobold.TTF)
		upload.Files[0].Name = "Go-Bold.ttf"
		client.POST("/api/fonts", upload).AssertCreated()

		fonts := client.GET("/api/fonts").AssertOK().Decode[[]api.FontResponse]()

		require.Len(t, fonts, 2)
		assert.Equal(t, "system:Go-Bold", fonts[1].Name)
		assert.False(t, fonts[1].System, "a copy can be deleted")
		assert.Equal(t, gobold.TTF, client.GET(fontPath("system:Go-Bold")).AssertOK().Body)
	})
}

func TestFontGetHandler(t *testing.T) {
	t.Parallel()

	t.Run("returns the file of a font", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t)
		client := h.asAdmin()
		created := client.POST("/api/fonts", newUpload(h.Faker, "ttf", gobold.TTF)).AssertCreated().Decode[api.FontResponse]()

		response := client.GET(fontPath(created.Name))

		response.AssertOK().AssertHeader("Content-Type", "font/ttf")
		assert.Equal(t, gobold.TTF, response.Body)
		assert.Equal(t, goregular.TTF, client.GET(fontPath(harnessFont)).AssertOK().Body, "a font of the operating system is served as well")
	})

	t.Run("returns not found for an unknown font", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t)

		for _, name := range []string{h.Faker.LetterN(8) + ".ttf", "system:" + h.Faker.LetterN(4), ".."} {
			response := h.asAdmin().GET(fontPath(name))

			response.AssertNotFound().AssertJSONPath("code", "not_found")
		}
	})
}

func TestFontCreateHandler(t *testing.T) {
	t.Parallel()

	t.Run("stores the font", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t)
		client := h.asAdmin()
		upload := newUpload(h.Faker, "TTF", goregular.TTF)

		created := client.POST("/api/fonts", upload).AssertCreated().Decode[api.FontResponse]()

		assert.Equal(t, upload.Files[0].Name, created.Name)
		assert.Equal(t, "Go", created.Family)
		assert.Equal(t, "Regular", created.Style)
		stored, err := h.Storage.Exists(t.Context(), "fonts/"+created.Name)
		require.NoError(t, err)
		assert.True(t, stored)
	})

	t.Run("replaces a font of the same name with replace", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t)
		client := h.asAdmin()
		upload := newUpload(h.Faker, "ttf", goregular.TTF)
		client.POST("/api/fonts", upload).AssertCreated()
		upload.Files[0].Content = gobold.TTF

		client.POST("/api/fonts?replace=true", upload).AssertCreated()

		stored, err := media.ReadAll(t.Context(), h.Storage, "fonts/"+upload.Files[0].Name)
		require.NoError(t, err)
		assert.Equal(t, upload.Files[0].Content, stored)
	})

	t.Run("rejects invalid input", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name   string
			change func(*apitest.Multipart, *gofakeit.Faker)
			field  string
			tag    string
		}{
			{
				name: "file that is no font",
				change: func(m *apitest.Multipart, f *gofakeit.Faker) {
					m.Files[0].Content = []byte(f.LoremIpsumSentence(8))
				},
				field: "file",
				tag:   "unsupported_type",
			},
			{
				name: "font with another extension",
				change: func(m *apitest.Multipart, f *gofakeit.Faker) {
					m.Files[0].Name = f.LetterN(8) + ".woff"
				},
				field: "file",
				tag:   "unsupported_type",
			},
			{
				name: "font that cannot be read",
				change: func(m *apitest.Multipart, f *gofakeit.Faker) {
					// The TrueType signature passes the type check, the tables cannot be read
					m.Files[0].Content = append([]byte{0, 1, 0, 0}, f.LoremIpsumSentence(8)...)
				},
				field: "file",
				tag:   "invalid_format",
			},
			{
				name: "missing file",
				change: func(m *apitest.Multipart, _ *gofakeit.Faker) {
					m.Files = nil
				},
				field: "file",
				tag:   "required",
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				h := newHarness(t)
				client := h.asAdmin()
				body := newUpload(h.Faker, "ttf", goregular.TTF)
				tt.change(&body, h.Faker)

				response := client.POST("/api/fonts", body)

				assertFieldError(t, response, tt.field, tt.tag)
				client.GET("/api/fonts").AssertOK().AssertJSONCount("", systemFontCount)
			})
		}
	})

	t.Run("rejects an invalid replace parameter", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t)
		client := h.asAdmin()

		response := client.POST("/api/fonts?replace="+h.Faker.LetterN(6), newUpload(h.Faker, "ttf", goregular.TTF))

		response.AssertBadRequest()
		client.GET("/api/fonts").AssertOK().AssertJSONCount("", systemFontCount)
	})

	t.Run("keeps a font of the same name without replace and names it", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t)
		client := h.asAdmin()
		upload := newUpload(h.Faker, "ttf", goregular.TTF)
		original := upload.Files[0].Content
		client.POST("/api/fonts", upload).AssertCreated()
		upload.Files[0].Content = gobold.TTF

		response := client.POST("/api/fonts", upload)

		response.AssertStatus(http.StatusConflict).
			AssertJSONPath("code", "exists").
			AssertJSONPath("name", upload.Files[0].Name)
		stored, err := media.ReadAll(t.Context(), h.Storage, "fonts/"+upload.Files[0].Name)
		require.NoError(t, err)
		assert.Equal(t, original, stored)
	})
}

func TestFontDeleteHandler(t *testing.T) {
	t.Parallel()

	t.Run("removes the font", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t)
		client := h.asAdmin()
		created := client.POST("/api/fonts", newUpload(h.Faker, "ttf", goregular.TTF)).AssertCreated().Decode[api.FontResponse]()

		response := client.DELETE(fontPath(created.Name))

		response.AssertNoContent()
		client.GET(fontPath(created.Name)).AssertNotFound()
	})

	t.Run("returns not found for an unknown font", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t)

		for _, name := range []string{h.Faker.LetterN(8) + ".ttf", harnessFont, ".."} {
			response := h.asAdmin().DELETE(fontPath(name))

			response.AssertNotFound().AssertJSONPath("code", "not_found")
		}
	})

	t.Run("keeps a font that layouts use and names them", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t)
		client := h.asAdmin()
		created := client.POST("/api/fonts", newUpload(h.Faker, "ttf", goregular.TTF)).AssertCreated().Decode[api.FontResponse]()
		layout := newLayoutSaveRequest(h.Faker, func(r *api.LayoutSaveRequest) { r.Master.Elements[0].Text.Font = created.Name })
		client.PUT(layoutPath(layout.Name), layout).AssertOK()

		response := client.DELETE(fontPath(created.Name))

		response.AssertStatus(http.StatusConflict).AssertJSON(api.InUseErrorResponse{
			Code:      "conflict",
			Message:   "the file is in use",
			UsedBy:    []string{layout.Name},
			RequestID: response.Header.Get("X-Request-ID"),
		})
		client.GET(fontPath(created.Name)).AssertOK()
	})
}

// fontPath returns the API path of a font.
func fontPath(name string) string {
	return "/api/fonts/" + url.PathEscape(name)
}
