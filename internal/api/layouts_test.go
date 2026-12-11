package api_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/font/gofont/goregular"

	"github.com/barthjs/photopi/internal/api"
)

func TestLayoutAccess(t *testing.T) {
	t.Parallel()

	testAccess(t, []accessRoute{
		{
			method: http.MethodGet,
			path:   "/api/print/layouts",
			statuses: map[*clientKind]int{
				clientGuest: http.StatusUnauthorized,
				clientAdmin: http.StatusOK,
			},
		},
		{
			method: http.MethodGet,
			path:   "/api/print/layouts/{name}",
			arrange: func(*harness) (string, any) {
				return layoutPath(defaultLayoutNames[0]), nil
			},
			statuses: map[*clientKind]int{
				clientGuest: http.StatusUnauthorized,
				clientAdmin: http.StatusOK,
			},
		},
		{
			method: http.MethodPut,
			path:   "/api/print/layouts/{name}",
			arrange: func(h *harness) (string, any) {
				request := newLayoutSaveRequest(h.Faker)
				return layoutPath(request.Name), request
			},
			statuses: map[*clientKind]int{
				clientGuest: http.StatusUnauthorized,
				clientAdmin: http.StatusOK,
			},
		},
		{
			method: http.MethodDelete,
			path:   "/api/print/layouts/{name}",
			arrange: func(*harness) (string, any) {
				return layoutPath(defaultLayoutNames[0]), nil
			},
			statuses: map[*clientKind]int{
				clientGuest: http.StatusUnauthorized,
				clientAdmin: http.StatusNoContent,
			},
		},
	})
}

func TestLayoutListHandler(t *testing.T) {
	t.Parallel()

	t.Run("returns the layouts sorted by name and marks the one in use", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t, withPrinting())

		layouts := h.asAdmin().GET("/api/print/layouts").AssertOK().Decode[[]api.LayoutResponse]()

		names := make([]string, 0, len(layouts))
		inUse := make([]string, 0, 1)
		for _, layout := range layouts {
			names = append(names, layout.Name)
			if layout.InUse {
				inUse = append(inUse, layout.Name)
			}
			assert.Positive(t, layout.Slots)
			assert.Positive(t, layout.Pages)
		}
		assert.Equal(t, defaultLayoutNames, names)
		assert.Equal(t, []string{h.Config.Print.Layout}, inUse)
	})
}

func TestLayoutGetHandler(t *testing.T) {
	t.Parallel()

	t.Run("returns the layout", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t)

		response := h.asAdmin().GET(layoutPath(defaultLayoutNames[0]))

		response.AssertOK().AssertJSONPath("name", defaultLayoutNames[0]).AssertJSONPath("pages.0.elements.0.slot.photoIndex", 1)
	})

	t.Run("returns not found for an unknown layout", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t)

		response := h.asAdmin().GET(layoutPath(layoutName(h.Faker)))

		response.AssertNotFound().AssertJSONPath("code", "not_found")
	})

	t.Run("returns not found for a malformed name", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t)

		response := h.asAdmin().GET(layoutPath(".."))

		response.AssertNotFound().AssertJSONPath("code", "not_found")
	})
}

func TestLayoutSaveHandler(t *testing.T) {
	t.Parallel()

	t.Run("stores the layout", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t)
		client := h.asAdmin()
		request := newLayoutSaveRequest(h.Faker, func(r *api.LayoutSaveRequest) {
			r.Pages[0].Elements[0].Locked = true
			r.Paper.SafeMarginMM = h.Faker.Float64Range(0, 50)
		})

		saved := client.PUT(layoutPath(request.Name), request).AssertOK().Decode[api.LayoutDetailResponse]()

		assert.Equal(t, request.Name, saved.Name)
		assert.Equal(t, request.Description, saved.Description)
		assert.InDelta(t, request.Paper.SafeMarginMM, saved.Paper.SafeMarginMM, 1e-9)
		require.Len(t, saved.Pages[0].Elements, len(request.Pages[0].Elements))
		assert.True(t, saved.Pages[0].Elements[0].Locked)
		assert.Equal(t, request.Pages[0].Elements[0].ID, saved.Pages[0].Elements[0].ID)
		require.Len(t, saved.Master.Elements, 1)
		assert.Equal(t, request.Master.Elements[0].Text.Color, saved.Master.Elements[0].Text.Color)
		assert.Equal(t, request.Master.Elements[0].Text.Template, saved.Master.Elements[0].Text.Template)
		exists, err := h.Storage.Exists(t.Context(), "layouts/"+request.Name+".yaml")
		require.NoError(t, err)
		assert.True(t, exists, "the layout is stored as a file named after it")
		client.GET(layoutPath(request.Name)).AssertOK().AssertJSON(saved)
		client.GET("/api/print/layouts").AssertJSONCount("", len(defaultLayoutNames)+1)
	})

	t.Run("replaces the layout", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t)
		client := h.asAdmin()
		layout := newLayoutSaveRequest(h.Faker)
		client.PUT(layoutPath(layout.Name), layout).AssertOK()
		replaced := newLayoutSaveRequest(h.Faker, func(r *api.LayoutSaveRequest) { r.Name = layout.Name })

		saved := client.PUT(layoutPath(layout.Name), replaced).AssertOK().Decode[api.LayoutDetailResponse]()

		assert.Equal(t, replaced.Description, saved.Description)
		client.GET(layoutPath(layout.Name)).AssertOK().AssertJSON(saved)
		client.GET("/api/print/layouts").AssertJSONCount("", len(defaultLayoutNames)+1)
	})

	t.Run("keeps a copy of a system font a text uses among the fonts, listed once", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t)
		client := h.asAdmin()
		request := newLayoutSaveRequest(h.Faker, func(r *api.LayoutSaveRequest) { r.Master.Elements[0].Text.Font = harnessFont })

		client.PUT(layoutPath(request.Name), request).AssertOK()

		stored, err := h.Storage.Exists(t.Context(), "fonts/GoRegular.ttf")
		require.NoError(t, err)
		assert.True(t, stored)
		client.GET("/api/fonts").AssertOK().AssertJSONCount("", systemFontCount)
	})

	t.Run("stores a text whose font is missing, which prints in the default font", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t)
		client := h.asAdmin()
		font := "system:" + h.Faker.LetterN(8)
		request := newLayoutSaveRequest(h.Faker, func(r *api.LayoutSaveRequest) { r.Master.Elements[0].Text.Font = font })

		saved := client.PUT(layoutPath(request.Name), request).AssertOK().Decode[api.LayoutDetailResponse]()

		assert.Equal(t, font, saved.Master.Elements[0].Text.Font)
	})

	t.Run("stores groups, images, and uploaded fonts", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t)
		client := h.asAdmin()
		font := client.POST("/api/fonts", newUpload(h.Faker, "ttf", goregular.TTF)).AssertCreated().Decode[api.FontResponse]()
		asset := client.POST("/api/assets", newUpload(h.Faker, "png", newPNG(t, h.Faker))).AssertCreated().Decode[api.AssetResponse]()
		request := newLayoutSaveRequest(h.Faker, func(r *api.LayoutSaveRequest) {
			r.Master.Elements[0].Text.Font = font.Name
			image := newLayoutElementRequest(h.Faker, "image")
			image.Image = &api.LayoutImageRequest{
				Asset:   asset.Name,
				Fit:     "cover",
				Opacity: h.Faker.Float64Range(0, 1),
			}
			group := newLayoutElementRequest(h.Faker, "group")
			group.Group = &api.LayoutGroupRequest{
				Children: append(r.Pages[0].Elements, image),
			}
			r.Pages[0].Elements = []api.LayoutElementRequest{
				group,
			}
		})

		saved := client.PUT(layoutPath(request.Name), request).AssertOK().Decode[api.LayoutDetailResponse]()

		require.Len(t, saved.Pages[0].Elements, 1)
		group := saved.Pages[0].Elements[0]
		assert.Zero(t, group.W, "a group has no box of its own")
		require.NotNil(t, group.Group)
		assert.Len(t, group.Group.Children, len(request.Pages[0].Elements[0].Group.Children))
		assert.Equal(t, asset.Name, group.Group.Children[len(group.Group.Children)-1].Image.Asset)
		client.GET(layoutPath(request.Name)).AssertOK().AssertJSON(saved)
		layouts := client.GET("/api/print/layouts").AssertOK().Decode[[]api.LayoutResponse]()
		slots := map[string]int{}
		for _, layout := range layouts {
			slots[layout.Name] = layout.Slots
		}
		assert.Equal(t, len(request.Pages[0].Elements[0].Group.Children)-1, slots[request.Name], "the slots in groups count")
	})

	t.Run("stores the longest name of wide characters", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t)
		client := h.asAdmin()
		// Characters of 4 bytes each give the longest file name the name limit allows
		name := make([]rune, 60)
		for i := range name {
			name[i] = rune(h.Faker.IntRange(0x1F600, 0x1F64F))
		}
		layout := newLayoutSaveRequest(h.Faker, func(r *api.LayoutSaveRequest) { r.Name = string(name) })

		client.PUT(layoutPath(layout.Name), layout).AssertOK()

		client.GET(layoutPath(layout.Name)).AssertOK().AssertJSONPath("name", layout.Name)
	})

	t.Run("rejects invalid input", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name   string
			change func(*api.LayoutSaveRequest, *gofakeit.Faker)
			field  string
			tag    string
		}{
			{
				name:   "missing name",
				change: func(r *api.LayoutSaveRequest, _ *gofakeit.Faker) { r.Name = "" },
				field:  "name",
				tag:    "required",
			},
			{
				name:   "empty description",
				change: func(r *api.LayoutSaveRequest, _ *gofakeit.Faker) { empty := ""; r.Description = &empty },
				field:  "description",
				tag:    "min",
			},
			{
				name: "paper wider than the limit",
				change: func(r *api.LayoutSaveRequest, f *gofakeit.Faker) {
					r.Paper.WidthMM = f.Float64Range(501, 1000)
				},
				field: "paper.widthMM",
				tag:   "max",
			},
			{
				name: "safe margin over the limit",
				change: func(r *api.LayoutSaveRequest, f *gofakeit.Faker) {
					r.Paper.SafeMarginMM = f.Float64Range(51, 100)
				},
				field: "paper.safeMarginMM",
				tag:   "lte",
			},
			{
				name:   "missing pages",
				change: func(r *api.LayoutSaveRequest, _ *gofakeit.Faker) { r.Pages = nil },
				field:  "pages",
				tag:    "required",
			},
			{
				name:   "page without elements",
				change: func(r *api.LayoutSaveRequest, _ *gofakeit.Faker) { r.Pages[0].Elements = nil },
				field:  "pages[0].elements",
				tag:    "required",
			},
			{
				name:   "invalid element ID",
				change: func(r *api.LayoutSaveRequest, _ *gofakeit.Faker) { r.Pages[0].Elements[0].ID = "a b" },
				field:  "pages[0].elements[0].id",
				tag:    "elementid",
			},
			{
				name:   "unknown element kind",
				change: func(r *api.LayoutSaveRequest, f *gofakeit.Faker) { r.Pages[0].Elements[0].Kind = f.Noun() },
				field:  "pages[0].elements[0].kind",
				tag:    "oneof",
			},
			{
				name:   "slot without its data",
				change: func(r *api.LayoutSaveRequest, _ *gofakeit.Faker) { r.Pages[0].Elements[0].Slot = nil },
				field:  "pages[0].elements[0].slot",
				tag:    "required_if",
			},
			{
				name: "slot with the data of a text",
				change: func(r *api.LayoutSaveRequest, _ *gofakeit.Faker) {
					r.Pages[0].Elements[0].Text = r.Master.Elements[0].Text
				},
				field: "pages[0].elements[0].text",
				tag:   "excluded_unless",
			},
			{
				name:   "element without a width",
				change: func(r *api.LayoutSaveRequest, _ *gofakeit.Faker) { r.Pages[0].Elements[0].W = 0 },
				field:  "pages[0].elements[0].w",
				tag:    "required_unless",
			},
			{
				name:   "photo index below one",
				change: func(r *api.LayoutSaveRequest, _ *gofakeit.Faker) { r.Pages[0].Elements[0].Slot.PhotoIndex = 0 },
				field:  "pages[0].elements[0].slot.photoIndex",
				tag:    "min",
			},
			{
				name:   "short text color",
				change: func(r *api.LayoutSaveRequest, _ *gofakeit.Faker) { r.Master.Elements[0].Text.Color = "#fff" },
				field:  "master.elements[0].text.color",
				tag:    "rgbcolor",
			},
			{
				name:   "unknown alignment",
				change: func(r *api.LayoutSaveRequest, f *gofakeit.Faker) { r.Master.Elements[0].Text.AlignX = f.Noun() },
				field:  "master.elements[0].text.alignX",
				tag:    "oneof",
			},
			{
				name: "font size below the minimum",
				change: func(r *api.LayoutSaveRequest, f *gofakeit.Faker) {
					r.Master.Elements[0].Text.FontSizePt = f.Float64Range(0, 5.9)
				},
				field: "master.elements[0].text.fontSizePt",
				tag:   "gte",
			},
			{
				name:   "name too long",
				change: func(r *api.LayoutSaveRequest, _ *gofakeit.Faker) { r.Name = strings.Repeat(r.Name[:1], 61) },
				field:  "name",
				tag:    "max",
			},
			{
				name:   "blank name",
				change: func(r *api.LayoutSaveRequest, _ *gofakeit.Faker) { r.Name = " " },
				field:  "name",
				tag:    "invalid",
			},
			{
				name:   "name outside the folder",
				change: func(r *api.LayoutSaveRequest, _ *gofakeit.Faker) { r.Name = ".." },
				field:  "name",
				tag:    "invalid",
			},
			{
				name:   "name a file system refuses",
				change: func(r *api.LayoutSaveRequest, _ *gofakeit.Faker) { r.Name += ":" },
				field:  "name",
				tag:    "invalid",
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				h := newHarness(t)
				client := h.asAdmin()
				request := newLayoutSaveRequest(h.Faker)
				name := request.Name
				tt.change(&request, h.Faker)
				// The path carries the changed name, so the name check of the store sees it.
				// An empty name has no route and keeps the original one.
				if request.Name != "" {
					name = request.Name
				}

				response := client.PUT(layoutPath(name), request)

				assertFieldError(t, response, tt.field, tt.tag)
				client.GET("/api/print/layouts").AssertJSONCount("", len(defaultLayoutNames))
			})
		}
	})

	t.Run("rejects a name other than the path", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t)
		client := h.asAdmin()
		layout := newLayoutSaveRequest(h.Faker)
		pathName := layoutName(h.Faker)

		response := client.PUT(layoutPath(pathName), layout)

		assertFieldError(t, response, "name", "invalid")
		client.GET(layoutPath(pathName)).AssertNotFound()
		client.GET(layoutPath(layout.Name)).AssertNotFound()
	})

	t.Run("rejects a layout that breaks the rules of layouts", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name   string
			change func(*api.LayoutSaveRequest, *gofakeit.Faker)
			field  string
			tag    string
		}{
			{
				name: "box past the right edge",
				change: func(r *api.LayoutSaveRequest, f *gofakeit.Faker) {
					r.Pages[0].Elements[0].X = f.Float64Range(0.6, 1)
					r.Pages[0].Elements[0].W = 0.5
				},
				field: "pages[0].elements[0].w",
				tag:   "on_page",
			},
			{
				name: "box past the bottom edge",
				change: func(r *api.LayoutSaveRequest, f *gofakeit.Faker) {
					r.Pages[0].Elements[0].Y = f.Float64Range(0.6, 1)
					r.Pages[0].Elements[0].H = 0.5
				},
				field: "pages[0].elements[0].h",
				tag:   "on_page",
			},
			{
				name: "page without a slot",
				change: func(r *api.LayoutSaveRequest, _ *gofakeit.Faker) {
					r.Pages[0].Elements = r.Master.Elements
					r.Master.Elements = nil
				},
				field: "pages[0].elements",
				tag:   "slot_required",
			},
			{
				name: "gap in the photo indices",
				change: func(r *api.LayoutSaveRequest, f *gofakeit.Faker) {
					r.Pages[0].Elements[0].Slot.PhotoIndex = f.IntRange(10, 20)
				},
				field: "pages[0].elements[0].slot.photoIndex",
				tag:   "photo_index_gap",
			},
			{
				name: "photo index used twice",
				change: func(r *api.LayoutSaveRequest, f *gofakeit.Faker) {
					duplicate := newLayoutElementRequest(f, "slot")
					duplicate.Slot = &api.LayoutSlotRequest{
						PhotoIndex: 1,
					}
					r.Pages = append(r.Pages, api.LayoutPageRequest{
						Elements: []api.LayoutElementRequest{
							duplicate,
						},
					})
				},
				field: "pages[1].elements[0].slot.photoIndex",
				tag:   "unique",
			},
			{
				name: "element ID used twice",
				change: func(r *api.LayoutSaveRequest, _ *gofakeit.Faker) {
					r.Master.Elements[0].ID = r.Pages[0].Elements[0].ID
				},
				field: "master.elements[0].id",
				tag:   "unique",
			},
			{
				name: "slot in the master",
				change: func(r *api.LayoutSaveRequest, _ *gofakeit.Faker) {
					r.Master.Elements = append(r.Master.Elements, r.Pages[0].Elements[0])
					r.Master.Elements[1].ID += "-master"
				},
				field: "master.elements[1].kind",
				tag:   "slot_in_master",
			},
			{
				name: "turned slot",
				change: func(r *api.LayoutSaveRequest, f *gofakeit.Faker) {
					r.Pages[0].Elements[0].RotationDeg = f.Float64Range(1, 180)
				},
				field: "pages[0].elements[0].rotationDeg",
				tag:   "not_rotatable",
			},
			{
				name: "unknown asset",
				change: func(r *api.LayoutSaveRequest, f *gofakeit.Faker) {
					image := newLayoutElementRequest(f, "image")
					image.Image = &api.LayoutImageRequest{
						Asset: f.LetterN(8) + ".png",
						Fit:   "contain",
					}
					r.Master.Elements = append(r.Master.Elements, image)
				},
				field: "master.elements[1].image.asset",
				tag:   "exists",
			},
			{
				name: "groups nested too deep",
				change: func(r *api.LayoutSaveRequest, f *gofakeit.Faker) {
					inner := r.Master.Elements[0]
					for range 5 {
						group := newLayoutElementRequest(f, "group")
						group.Group = &api.LayoutGroupRequest{
							Children: []api.LayoutElementRequest{
								inner,
							},
						}
						inner = group
					}
					r.Master.Elements = []api.LayoutElementRequest{
						inner,
					}
				},
				field: "master.elements[0].group.children[0].group.children[0].group.children[0].group.children[0].group",
				tag:   "max_depth",
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				h := newHarness(t)
				client := h.asAdmin()
				request := newLayoutSaveRequest(h.Faker)
				tt.change(&request, h.Faker)

				response := client.PUT(layoutPath(request.Name), request)

				assertFieldError(t, response, tt.field, tt.tag)
				client.GET(layoutPath(request.Name)).AssertNotFound()
			})
		}
	})

	t.Run("stores nothing for a guest", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t)
		request := newLayoutSaveRequest(h.Faker)

		h.Client.PUT(layoutPath(request.Name), request).AssertUnauthorized()

		h.asAdmin().GET(layoutPath(request.Name)).AssertNotFound()
	})
}

func TestLayoutDeleteHandler(t *testing.T) {
	t.Parallel()

	t.Run("removes the layout", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t)
		client := h.asAdmin()

		response := client.DELETE(layoutPath(defaultLayoutNames[0]))

		response.AssertNoContent()
		client.GET(layoutPath(defaultLayoutNames[0])).AssertNotFound()
		client.GET("/api/print/layouts").AssertJSONCount("", len(defaultLayoutNames)-1)
	})

	t.Run("returns not found for an unknown layout", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t)

		response := h.asAdmin().DELETE(layoutPath(layoutName(h.Faker)))

		response.AssertNotFound().AssertJSONPath("code", "not_found")
	})

	t.Run("returns not found for a malformed name", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t)
		client := h.asAdmin()

		response := client.DELETE(layoutPath(".."))

		response.AssertNotFound().AssertJSONPath("code", "not_found")
		client.GET("/api/print/layouts").AssertJSONCount("", len(defaultLayoutNames))
	})

	t.Run("keeps the configured layout", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t, withPrinting())
		client := h.asAdmin()

		response := client.DELETE(layoutPath(h.Config.Print.Layout))

		response.AssertStatus(http.StatusConflict).AssertJSONPath("code", "conflict")
		client.GET(layoutPath(h.Config.Print.Layout)).AssertOK()
	})

	t.Run("keeps the layout for a guest", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t)

		h.Client.DELETE(layoutPath(defaultLayoutNames[0])).AssertUnauthorized()

		h.asAdmin().GET(layoutPath(defaultLayoutNames[0])).AssertOK()
	})
}
