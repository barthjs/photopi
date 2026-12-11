package api_test

import (
	"bytes"
	"image"
	"net/http"
	"net/url"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/barthjs/photopi/internal/api"
	"github.com/barthjs/photopi/internal/apitest"
	"github.com/barthjs/photopi/internal/media"
)

func TestAssetAccess(t *testing.T) {
	t.Parallel()

	testAccess(t, []accessRoute{
		{
			method: http.MethodGet,
			path:   "/api/assets",
			statuses: map[*clientKind]int{
				clientGuest: http.StatusUnauthorized,
				clientAdmin: http.StatusOK,
			},
		},
		{
			method: http.MethodGet,
			path:   "/api/assets/{name}",
			arrange: func(h *harness) (string, any) {
				created := h.asAdmin().POST("/api/assets", newUpload(h.Faker, "png", newPNG(h.t, h.Faker))).AssertCreated().Decode[api.AssetResponse]()
				return assetPath(created.Name), nil
			},
			statuses: map[*clientKind]int{
				clientGuest: http.StatusUnauthorized,
				clientAdmin: http.StatusOK,
			},
		},
		{
			method: http.MethodPost,
			path:   "/api/assets",
			arrange: func(h *harness) (string, any) {
				return "/api/assets", newUpload(h.Faker, "png", newPNG(h.t, h.Faker))
			},
			statuses: map[*clientKind]int{
				clientGuest: http.StatusUnauthorized,
				clientAdmin: http.StatusCreated,
			},
		},
		{
			method: http.MethodDelete,
			path:   "/api/assets/{name}",
			arrange: func(h *harness) (string, any) {
				created := h.asAdmin().POST("/api/assets", newUpload(h.Faker, "png", newPNG(h.t, h.Faker))).AssertCreated().Decode[api.AssetResponse]()
				return assetPath(created.Name), nil
			},
			statuses: map[*clientKind]int{
				clientGuest: http.StatusUnauthorized,
				clientAdmin: http.StatusNoContent,
			},
		},
	})
}

func TestAssetListHandler(t *testing.T) {
	t.Parallel()

	t.Run("returns the assets with their size", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t)
		client := h.asAdmin()
		created := client.POST("/api/assets", newUpload(h.Faker, "png", newPNG(t, h.Faker))).AssertCreated().Decode[api.AssetResponse]()

		response := client.GET("/api/assets")

		response.AssertOK().AssertJSON([]api.AssetResponse{created})
	})
}

func TestAssetGetHandler(t *testing.T) {
	t.Parallel()

	t.Run("returns the file of an asset", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t)
		client := h.asAdmin()
		data := newJPEG(t, h.Faker)
		created := client.POST("/api/assets", newUpload(h.Faker, "jpeg", data)).AssertCreated().Decode[api.AssetResponse]()

		response := client.GET(assetPath(created.Name))

		response.AssertOK().AssertHeader("Content-Type", "image/jpeg")
		assert.Equal(t, data, response.Body)
	})

	t.Run("returns not found for an unknown asset", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t)

		for _, name := range []string{h.Faker.LetterN(8) + ".png", ".."} {
			response := h.asAdmin().GET(assetPath(name))

			response.AssertNotFound().AssertJSONPath("code", "not_found")
		}
	})
}

func TestAssetCreateHandler(t *testing.T) {
	t.Parallel()

	t.Run("stores the asset under the extension of its format", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t)
		client := h.asAdmin()
		data := newPNG(t, h.Faker)
		base := h.Faker.LetterN(10)
		decoded, _, err := image.DecodeConfig(bytes.NewReader(data))
		require.NoError(t, err)

		created := client.POST("/api/assets", apitest.Multipart{
			Files: []apitest.File{
				{
					Field:   "file",
					Name:    base + ".jpg",
					Content: data,
				},
			},
		}).AssertCreated().Decode[api.AssetResponse]()

		assert.Equal(t, api.AssetResponse{
			Name:   base + ".png",
			Width:  decoded.Width,
			Height: decoded.Height,
		}, created)
		stored, err := h.Storage.Exists(t.Context(), "assets/"+created.Name)
		require.NoError(t, err)
		assert.True(t, stored)
	})

	t.Run("replaces an asset of the same name with replace", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t)
		client := h.asAdmin()
		upload := newUpload(h.Faker, "png", newPNG(t, h.Faker))
		client.POST("/api/assets", upload).AssertCreated()
		upload.Files[0].Content = newPNG(t, h.Faker)

		client.POST("/api/assets?replace=true", upload).AssertCreated()

		stored, err := media.ReadAll(t.Context(), h.Storage, "assets/"+upload.Files[0].Name)
		require.NoError(t, err)
		assert.Equal(t, upload.Files[0].Content, stored)
	})

	t.Run("rejects invalid input", func(t *testing.T) {
		t.Parallel()

		faker := apitest.Faker(t)
		oversizedData := newOversizedPNG(t, faker)

		tests := []struct {
			name   string
			change func(*apitest.Multipart, *gofakeit.Faker)
			field  string
			tag    string
		}{
			{
				name: "file that is no image",
				change: func(m *apitest.Multipart, f *gofakeit.Faker) {
					m.Files[0].Content = []byte(f.LoremIpsumSentence(8))
				},
				field: "file",
				tag:   "unsupported_type",
			},
			{
				name: "image above the pixel budget",
				change: func(m *apitest.Multipart, _ *gofakeit.Faker) {
					m.Files[0].Content = oversizedData
				},
				field: "file",
				tag:   "resolution_too_high",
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
				body := newUpload(h.Faker, "png", newPNG(t, h.Faker))
				tt.change(&body, h.Faker)

				response := client.POST("/api/assets", body)

				assertFieldError(t, response, tt.field, tt.tag)
				client.GET("/api/assets").AssertOK().AssertJSONCount("", 0)
			})
		}
	})

	t.Run("rejects an invalid replace parameter", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t)
		client := h.asAdmin()

		response := client.POST("/api/assets?replace="+h.Faker.LetterN(6), newUpload(h.Faker, "png", newPNG(t, h.Faker)))

		response.AssertBadRequest()
		client.GET("/api/assets").AssertOK().AssertJSONCount("", 0)
	})

	t.Run("keeps an asset of the same name without replace and names it", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t)
		client := h.asAdmin()
		upload := newUpload(h.Faker, "png", newPNG(t, h.Faker))
		original := upload.Files[0].Content
		client.POST("/api/assets", upload).AssertCreated()
		upload.Files[0].Content = newPNG(t, h.Faker)

		response := client.POST("/api/assets", upload)

		response.AssertStatus(http.StatusConflict).
			AssertJSONPath("code", "exists").
			AssertJSONPath("name", upload.Files[0].Name)
		stored, err := media.ReadAll(t.Context(), h.Storage, "assets/"+upload.Files[0].Name)
		require.NoError(t, err)
		assert.Equal(t, original, stored)
	})
}

func TestAssetDeleteHandler(t *testing.T) {
	t.Parallel()

	t.Run("removes the asset", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t)
		client := h.asAdmin()
		created := client.POST("/api/assets", newUpload(h.Faker, "png", newPNG(t, h.Faker))).AssertCreated().Decode[api.AssetResponse]()

		response := client.DELETE(assetPath(created.Name))

		response.AssertNoContent()
		client.GET("/api/assets").AssertOK().AssertJSONCount("", 0)
	})

	t.Run("returns not found for an unknown asset", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t)

		for _, name := range []string{h.Faker.LetterN(8) + ".png", ".."} {
			response := h.asAdmin().DELETE(assetPath(name))

			response.AssertNotFound().AssertJSONPath("code", "not_found")
		}
	})

	t.Run("keeps an asset that layouts use and names them", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t)
		client := h.asAdmin()
		created := client.POST("/api/assets", newUpload(h.Faker, "png", newPNG(t, h.Faker))).AssertCreated().Decode[api.AssetResponse]()
		layout := newLayoutSaveRequest(h.Faker, func(r *api.LayoutSaveRequest) {
			image := newLayoutElementRequest(h.Faker, "image")
			image.Image = &api.LayoutImageRequest{
				Asset:   created.Name,
				Fit:     "contain",
				Opacity: 1,
			}
			r.Master.Elements = append(r.Master.Elements, image)
		})
		client.PUT(layoutPath(layout.Name), layout).AssertOK()

		response := client.DELETE(assetPath(created.Name))

		response.AssertStatus(http.StatusConflict).AssertJSONPath("usedBy.0", layout.Name)
		client.GET(assetPath(created.Name)).AssertOK()
	})
}

// assetPath returns the API path of an asset.
func assetPath(name string) string {
	return "/api/assets/" + url.PathEscape(name)
}
