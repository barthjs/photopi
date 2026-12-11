package api

import (
	"net/http"
	"regexp"

	"github.com/go-playground/validator/v10"

	"github.com/barthjs/photopi/internal/domain"
)

// layoutListHandler lists every stored print layout.
//
//	@Summary		List layouts
//	@Description	Lists every stored print layout available to compose a run's captures onto (Admin only).
//	@Tags			print
//	@Produce		json
//	@Success		200	{array}		LayoutResponse
//	@Failure		401	{object}	ErrorResponse
//	@Failure		500	{object}	ErrorResponse
//	@Security		SessionAuth
//	@Router			/print/layouts [get]
func (a *API) layoutListHandler(w http.ResponseWriter, r *http.Request) {
	layouts, err := a.layoutService.List(r.Context())
	if err != nil {
		a.respondError(w, r, err)
		return
	}

	response := make([]LayoutResponse, 0, len(layouts))
	for _, l := range layouts {
		response = append(response, toLayoutResponse(l, a.layoutInUse(l.Name)))
	}

	a.writeJSON(w, r, http.StatusOK, response, nil)
}

type LayoutResponse struct {
	Name          string  `json:"name"`
	Description   *string `json:"description"`
	PaperWidthMM  float64 `json:"paperWidthMM"`
	PaperHeightMM float64 `json:"paperHeightMM"`
	// Slots is the total slot count summed across every page.
	Slots int `json:"slots"`
	Pages int `json:"pages"`
	// InUse is true for the layout the running or the saved configuration prints with,
	// which can be neither deleted nor renamed.
	InUse bool `json:"inUse"`
}

// toLayoutResponse maps a layout to its summary response.
func toLayoutResponse(l domain.Layout, inUse bool) LayoutResponse {
	slots := 0
	for _, page := range l.Pages {
		slots += len(page.Slots())
	}

	return LayoutResponse{
		Name:          l.Name,
		Description:   l.Description,
		PaperWidthMM:  l.Paper.WidthMM,
		PaperHeightMM: l.Paper.HeightMM,
		Slots:         slots,
		Pages:         len(l.Pages),
		InUse:         inUse,
	}
}

// layoutGetHandler returns one stored print layout with its pages and elements.
//
//	@Summary		Get layout
//	@Description	Returns one stored print layout with its pages and elements (Admin only).
//	@Tags			print
//	@Produce		json
//	@Param			name	path		string	true	"Layout name"
//	@Success		200		{object}	LayoutDetailResponse
//	@Failure		401		{object}	ErrorResponse
//	@Failure		404		{object}	ErrorResponse
//	@Failure		500		{object}	ErrorResponse
//	@Security		SessionAuth
//	@Router			/print/layouts/{name} [get]
func (a *API) layoutGetHandler(w http.ResponseWriter, r *http.Request) {
	layout, err := a.layoutService.Get(r.Context(), pathParam(r, "name"))
	if err != nil {
		a.respondError(w, r, err)
		return
	}

	a.writeJSON(w, r, http.StatusOK, toLayoutDetailResponse(*layout), nil)
}

type LayoutDetailResponse struct {
	Name        string               `json:"name"`
	Description *string              `json:"description"`
	Paper       LayoutPaperResponse  `json:"paper"`
	Pages       []LayoutPageResponse `json:"pages"`
	Master      LayoutMasterResponse `json:"master"`
}

type LayoutPaperResponse struct {
	WidthMM  float64 `json:"widthMM"`
	HeightMM float64 `json:"heightMM"`
	// SafeMarginMM is a guide in the editor, printing ignores it.
	SafeMarginMM float64 `json:"safeMarginMM"`
}

type LayoutPageResponse struct {
	// Elements are in stacking order, the last one on top.
	Elements []LayoutElementResponse `json:"elements"`
}

type LayoutMasterResponse struct {
	// Elements are drawn on every page, above the elements of the page.
	Elements []LayoutElementResponse `json:"elements"`
}

type LayoutElementResponse struct {
	ID   string `json:"id"`
	Kind string `json:"kind" enums:"slot,text,image,group"`
	Name string `json:"name"`
	// X, Y, W, and H place the box relative to the page size. A group has no box of its own.
	X float64 `json:"x"`
	Y float64 `json:"y"`
	W float64 `json:"w"`
	H float64 `json:"h"`
	// RotationDeg turns the box clockwise around its center.
	RotationDeg float64 `json:"rotationDeg"`
	// Locked only keeps the element in place in the editor, printing ignores it.
	Locked bool                 `json:"locked"`
	Slot   *LayoutSlotResponse  `json:"slot,omitempty"`
	Text   *LayoutTextResponse  `json:"text,omitempty"`
	Image  *LayoutImageResponse `json:"image,omitempty"`
	Group  *LayoutGroupResponse `json:"group,omitempty"`
}

type LayoutSlotResponse struct {
	// PhotoIndex numbers the photos of a run from 1 over all pages.
	PhotoIndex int `json:"photoIndex"`
}

type LayoutTextResponse struct {
	Template   string  `json:"template"`
	Font       string  `json:"font"`
	FontSizePt float64 `json:"fontSizePt"`
	FitToBox   bool    `json:"fitToBox"`
	Color      string  `json:"color"`
	AlignX     string  `json:"alignX" enums:"left,center,right"`
	AlignY     string  `json:"alignY" enums:"top,middle,bottom"`
	// LineHeight is the distance of two baselines as a multiple of the font size.
	LineHeight float64                  `json:"lineHeight"`
	Background LayoutBackgroundResponse `json:"background"`
}

type LayoutBackgroundResponse struct {
	Enabled bool    `json:"enabled"`
	Color   string  `json:"color"`
	Opacity float64 `json:"opacity"`
}

type LayoutImageResponse struct {
	Asset   string  `json:"asset"`
	Fit     string  `json:"fit" enums:"contain,cover"`
	Opacity float64 `json:"opacity"`
}

type LayoutGroupResponse struct {
	Children []LayoutElementResponse `json:"children"`
}

type LayoutSaveRequest struct {
	// Name matches the name in the path and names the file, so 60 characters of up to 4 bytes
	// stay within the 255 bytes a file name may have.
	Name        string              `json:"name" validate:"required,min=1,max=60"`
	Description *string             `json:"description" validate:"omitempty,min=1,max=1000"`
	Paper       LayoutPaperRequest  `json:"paper"`
	Pages       []LayoutPageRequest `json:"pages" validate:"required,min=1,max=10,dive"`
	Master      LayoutMasterRequest `json:"master"`
}

type LayoutPaperRequest struct {
	// WidthMM is capped, since the collage allocates a canvas of mm/25.4*renderDPI pixels per side,
	// which could run out of memory on a device with little RAM.
	WidthMM float64 `json:"widthMM" validate:"gt=0,max=500"`
	// HeightMM is capped like WidthMM.
	HeightMM float64 `json:"heightMM" validate:"gt=0,max=500"`
	// SafeMarginMM is a guide in the editor, printing ignores it.
	SafeMarginMM float64 `json:"safeMarginMM" validate:"gte=0,lte=50"`
}

type LayoutPageRequest struct {
	// Elements are in stacking order, the last one on top. Every page needs a slot.
	Elements []LayoutElementRequest `json:"elements" validate:"required,min=1,max=50,dive"`
}

type LayoutMasterRequest struct {
	// Elements are drawn on every page, above the elements of the page, and hold no slot.
	Elements []LayoutElementRequest `json:"elements" validate:"max=50,dive"`
}

type LayoutElementRequest struct {
	ID   string `json:"id" validate:"required,elementid"`
	Kind string `json:"kind" validate:"required,oneof=slot text image group" enums:"slot,text,image,group"`
	Name string `json:"name" validate:"max=60"`
	// X, Y, W, and H place the box relative to the page size, which it may not leave. A group has no box of its own.
	X float64 `json:"x" validate:"gte=0,lte=1"`
	Y float64 `json:"y" validate:"gte=0,lte=1"`
	W float64 `json:"w" validate:"required_unless=Kind group,gte=0,lte=1"`
	H float64 `json:"h" validate:"required_unless=Kind group,gte=0,lte=1"`
	// RotationDeg turns the box clockwise around its center, only texts and images turn.
	RotationDeg float64 `json:"rotationDeg" validate:"gte=-180,lte=180"`
	// Locked only keeps the element in place in the editor, printing ignores it.
	Locked bool                `json:"locked"`
	Slot   *LayoutSlotRequest  `json:"slot" validate:"required_if=Kind slot,excluded_unless=Kind slot"`
	Text   *LayoutTextRequest  `json:"text" validate:"required_if=Kind text,excluded_unless=Kind text"`
	Image  *LayoutImageRequest `json:"image" validate:"required_if=Kind image,excluded_unless=Kind image"`
	Group  *LayoutGroupRequest `json:"group" validate:"required_if=Kind group,excluded_unless=Kind group"`
}

type LayoutSlotRequest struct {
	// PhotoIndex numbers the photos of a run from 1 over all pages, without gaps.
	PhotoIndex int `json:"photoIndex" validate:"min=1,max=500"`
}

type LayoutTextRequest struct {
	// Template may hold the placeholders {{eventName}}, {{date}}, {{time}}, {{page}}, and {{pages}}.
	Template string `json:"template" validate:"max=1024"`
	// Font names a font of the font list. A missing font, also an empty name, prints in the default font of the list.
	Font       string  `json:"font" validate:"max=255"`
	FontSizePt float64 `json:"fontSizePt" validate:"gte=6,lte=200"`
	// FitToBox shrinks the font down to 6 pt until the text fits its box.
	FitToBox bool   `json:"fitToBox"`
	Color    string `json:"color" validate:"rgbcolor"`
	AlignX   string `json:"alignX" validate:"oneof=left center right" enums:"left,center,right"`
	AlignY   string `json:"alignY" validate:"oneof=top middle bottom" enums:"top,middle,bottom"`
	// LineHeight is the distance of two baselines as a multiple of the font size.
	LineHeight float64                 `json:"lineHeight" validate:"gte=0.5,lte=3"`
	Background LayoutBackgroundRequest `json:"background"`
}

type LayoutBackgroundRequest struct {
	Enabled bool    `json:"enabled"`
	Color   string  `json:"color" validate:"rgbcolor"`
	Opacity float64 `json:"opacity" validate:"gte=0,lte=1"`
}

type LayoutImageRequest struct {
	// Asset names an image of the asset list.
	Asset   string  `json:"asset" validate:"required,max=255"`
	Fit     string  `json:"fit" validate:"oneof=contain cover" enums:"contain,cover"`
	Opacity float64 `json:"opacity" validate:"gte=0,lte=1"`
}

type LayoutGroupRequest struct {
	// Children are in stacking order. Groups nest at most four deep.
	Children []LayoutElementRequest `json:"children" validate:"required,min=1,max=50,dive"`
}

// layoutSaveHandler creates or replaces a print layout.
//
//	@Summary		Save layout
//	@Description	Creates or replaces the print layout with the given name, which has to match the name in the body (Admin only).
//	@Tags			print
//	@Accept			json
//	@Produce		json
//	@Param			name	path		string				true	"Layout name"
//	@Param			request	body		LayoutSaveRequest	true	"Layout"
//	@Success		200		{object}	LayoutDetailResponse
//	@Failure		400		{object}	ErrorResponse
//	@Failure		401		{object}	ErrorResponse
//	@Failure		422		{object}	ValidationErrorResponse
//	@Failure		500		{object}	ErrorResponse
//	@Security		SessionAuth
//	@Router			/print/layouts/{name} [put]
func (a *API) layoutSaveHandler(w http.ResponseWriter, r *http.Request) {
	req, ok := a.decodeJSON[LayoutSaveRequest](w, r)
	if !ok {
		return
	}

	layout := req.toLayout()
	if err := a.layoutService.Save(r.Context(), pathParam(r, "name"), layout); err != nil {
		a.respondError(w, r, err)
		return
	}

	a.writeJSON(w, r, http.StatusOK, toLayoutDetailResponse(layout), nil)
}

// toLayout maps the request to the layout it stores.
func (r LayoutSaveRequest) toLayout() domain.Layout {
	pages := make([]domain.LayoutPage, 0, len(r.Pages))
	for _, p := range r.Pages {
		pages = append(pages, domain.LayoutPage{
			Elements: toLayoutElements(p.Elements),
		})
	}

	return domain.Layout{
		Name:        r.Name,
		Description: r.Description,
		Paper: domain.LayoutPaper{
			WidthMM:      r.Paper.WidthMM,
			HeightMM:     r.Paper.HeightMM,
			SafeMarginMM: r.Paper.SafeMarginMM,
		},
		Pages: pages,
		Master: domain.LayoutMaster{
			Elements: toLayoutElements(r.Master.Elements),
		},
	}
}

// toLayoutElements maps requested elements and their groups to the elements a layout stores.
func toLayoutElements(requests []LayoutElementRequest) []domain.LayoutElement {
	elements := make([]domain.LayoutElement, 0, len(requests))
	for _, e := range requests {
		element := domain.LayoutElement{
			ID:          e.ID,
			Kind:        domain.LayoutElementKind(e.Kind),
			Name:        e.Name,
			X:           e.X,
			Y:           e.Y,
			W:           e.W,
			H:           e.H,
			RotationDeg: e.RotationDeg,
			Locked:      e.Locked,
		}
		if e.Slot != nil {
			element.Slot = &domain.LayoutSlot{
				PhotoIndex: e.Slot.PhotoIndex,
			}
		}
		if e.Text != nil {
			element.Text = &domain.LayoutText{
				Template:   e.Text.Template,
				Font:       e.Text.Font,
				FontSizePt: e.Text.FontSizePt,
				FitToBox:   e.Text.FitToBox,
				Color:      e.Text.Color,
				AlignX:     domain.LayoutTextAlignX(e.Text.AlignX),
				AlignY:     domain.LayoutTextAlignY(e.Text.AlignY),
				LineHeight: e.Text.LineHeight,
				Background: domain.LayoutBackground{
					Enabled: e.Text.Background.Enabled,
					Color:   e.Text.Background.Color,
					Opacity: e.Text.Background.Opacity,
				},
			}
		}
		if e.Image != nil {
			element.Image = &domain.LayoutImage{
				Asset:   e.Image.Asset,
				Fit:     domain.LayoutImageFit(e.Image.Fit),
				Opacity: e.Image.Opacity,
			}
		}
		if e.Group != nil {
			// A group spans its children, so a box sent along is dropped
			element.X, element.Y, element.W, element.H = 0, 0, 0, 0
			element.Group = &domain.LayoutGroup{
				Children: toLayoutElements(e.Group.Children),
			}
		}
		elements = append(elements, element)
	}
	return elements
}

// layoutDeleteHandler deletes a print layout, except the one the running or the saved configuration uses.
//
//	@Summary		Delete layout
//	@Description	Deletes the print layout with the given name. The layout configured for printing cannot be deleted (Admin only).
//	@Tags			print
//	@Param			name	path	string	true	"Layout name"
//	@Success		204
//	@Failure		401	{object}	ErrorResponse
//	@Failure		404	{object}	ErrorResponse
//	@Failure		409	{object}	ErrorResponse
//	@Failure		500	{object}	ErrorResponse
//	@Security		SessionAuth
//	@Router			/print/layouts/{name} [delete]
func (a *API) layoutDeleteHandler(w http.ResponseWriter, r *http.Request) {
	name := pathParam(r, "name")

	if a.layoutInUse(name) {
		a.conflictResponse(w, r, "the layout is configured for printing")
		return
	}

	if err := a.layoutService.Delete(r.Context(), name); err != nil {
		a.respondError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// toLayoutDetailResponse maps a layout to its detail response.
func toLayoutDetailResponse(l domain.Layout) LayoutDetailResponse {
	pages := make([]LayoutPageResponse, 0, len(l.Pages))
	for _, page := range l.Pages {
		pages = append(pages, LayoutPageResponse{
			Elements: toLayoutElementResponses(page.Elements),
		})
	}

	return LayoutDetailResponse{
		Name:        l.Name,
		Description: l.Description,
		Paper: LayoutPaperResponse{
			WidthMM:      l.Paper.WidthMM,
			HeightMM:     l.Paper.HeightMM,
			SafeMarginMM: l.Paper.SafeMarginMM,
		},
		Pages: pages,
		Master: LayoutMasterResponse{
			Elements: toLayoutElementResponses(l.Master.Elements),
		},
	}
}

// toLayoutElementResponses maps elements and their groups to their responses.
func toLayoutElementResponses(elements []domain.LayoutElement) []LayoutElementResponse {
	responses := make([]LayoutElementResponse, 0, len(elements))
	for _, e := range elements {
		response := LayoutElementResponse{
			ID:          e.ID,
			Kind:        string(e.Kind),
			Name:        e.Name,
			X:           e.X,
			Y:           e.Y,
			W:           e.W,
			H:           e.H,
			RotationDeg: e.RotationDeg,
			Locked:      e.Locked,
		}
		if e.Slot != nil {
			response.Slot = &LayoutSlotResponse{
				PhotoIndex: e.Slot.PhotoIndex,
			}
		}
		if e.Text != nil {
			response.Text = &LayoutTextResponse{
				Template:   e.Text.Template,
				Font:       e.Text.Font,
				FontSizePt: e.Text.FontSizePt,
				FitToBox:   e.Text.FitToBox,
				Color:      e.Text.Color,
				AlignX:     string(e.Text.AlignX),
				AlignY:     string(e.Text.AlignY),
				LineHeight: e.Text.LineHeight,
				Background: LayoutBackgroundResponse{
					Enabled: e.Text.Background.Enabled,
					Color:   e.Text.Background.Color,
					Opacity: e.Text.Background.Opacity,
				},
			}
		}
		if e.Image != nil {
			response.Image = &LayoutImageResponse{
				Asset:   e.Image.Asset,
				Fit:     string(e.Image.Fit),
				Opacity: e.Image.Opacity,
			}
		}
		if e.Group != nil {
			response.Group = &LayoutGroupResponse{
				Children: toLayoutElementResponses(e.Group.Children),
			}
		}
		responses = append(responses, response)
	}
	return responses
}

// layoutInUse reports whether the running or the saved configuration prints with the layout.
func (a *API) layoutInUse(name string) bool {
	return name == a.configService.PrintLayout() || name == a.printService.Layout()
}

// init registers the rules of the layout DTOs with the validator.
func init() {
	// The built-in hexcolor tag also accepts short and alpha forms, which the collage renderer cannot draw,
	// so a layout color is checked for #rrggbb only.
	if err := v.RegisterValidation("rgbcolor", validateRGBColor); err != nil {
		panic(err)
	}
	if err := v.RegisterValidation("elementid", validateElementID); err != nil {
		panic(err)
	}
}

// rgbColorPattern matches a color as #rrggbb.
var rgbColorPattern = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// validateRGBColor reports whether the field holds a color as #rrggbb.
func validateRGBColor(fl validator.FieldLevel) bool {
	return rgbColorPattern.MatchString(fl.Field().String())
}

// elementIDPattern matches the ID of a layout element, which the editor creates as random hex characters.
var elementIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,36}$`)

// validateElementID reports whether the field holds the ID of a layout element.
func validateElementID(fl validator.FieldLevel) bool {
	return elementIDPattern.MatchString(fl.Field().String())
}
