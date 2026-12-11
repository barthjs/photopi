package api

import (
	"net/http"
	"path"
	"strings"

	"github.com/barthjs/photopi/internal/domain"
)

const (
	maxFontUploadMB = 20
)

// allowedFontUploadTypes are the types http.DetectContentType reports for TrueType and OpenType files.
var allowedFontUploadTypes = []string{
	"font/ttf",
	"font/otf",
}

// fontListHandler lists the fonts of the application and of the operating system and the uploaded ones.
//
//	@Summary		List fonts
//	@Description	Lists the fonts that come with PhotoPi and those of the operating system the server runs on, followed by the uploaded ones (Admin only).
//	@Tags			fonts
//	@Produce		json
//	@Success		200	{array}		FontResponse
//	@Failure		401	{object}	ErrorResponse
//	@Failure		500	{object}	ErrorResponse
//	@Security		SessionAuth
//	@Router			/fonts [get]
func (a *API) fontListHandler(w http.ResponseWriter, r *http.Request) {
	fonts, err := a.fontService.List(r.Context())
	if err != nil {
		a.respondError(w, r, err)
		return
	}

	response := make([]FontResponse, 0, len(fonts))
	for _, f := range fonts {
		response = append(response, toFontResponse(f))
	}

	a.writeJSON(w, r, http.StatusOK, response, nil)
}

type FontResponse struct {
	// Name is the file name of an uploaded font, or "system:" followed by the PostScript name
	// of a font that comes with PhotoPi or with the operating system.
	Name   string `json:"name"`
	Family string `json:"family"`
	Style  string `json:"style"`
	// System marks a font that comes with PhotoPi or with the operating system, which cannot be deleted.
	System bool `json:"system"`
	// Default marks the font a new text starts with and the print uses in place of a missing font.
	Default bool `json:"default"`
	// Ascent and Descent are the extent above and below the baseline at a font size of 1.
	Ascent  float64 `json:"ascent"`
	Descent float64 `json:"descent"`
}

// fontGetHandler returns the file of a font, which the editor loads to measure and show texts like the print.
//
//	@Summary		Get font
//	@Description	Returns the file of a font by name (Admin only).
//	@Tags			fonts
//	@Produce		font/ttf,font/otf
//	@Param			name	path	string	true	"Font name"
//	@Success		200
//	@Failure		401	{object}	ErrorResponse
//	@Failure		404	{object}	ErrorResponse
//	@Failure		500	{object}	ErrorResponse
//	@Security		SessionAuth
//	@Router			/fonts/{name} [get]
func (a *API) fontGetHandler(w http.ResponseWriter, r *http.Request) {
	name := pathParam(r, "name")

	data, err := a.fontService.Get(r.Context(), name)
	if err != nil {
		a.respondError(w, r, err)
		return
	}

	contentType := "font/ttf"
	if strings.EqualFold(path.Ext(name), ".otf") {
		contentType = "font/otf"
	}
	writeDownloadHeaders(w, contentType, name)
	_, _ = w.Write(data)
}

// fontCreateHandler stores an uploaded TrueType or OpenType file as a font.
//
//	@Summary		Create font
//	@Description	Stores an uploaded TTF or OTF file as a font. A font of the same name is only replaced with replace, otherwise the request fails with 409 (Admin only).
//	@Tags			fonts
//	@Accept			multipart/form-data
//	@Produce		json
//	@Param			replace	query		bool	false	"Replace a font of the same name"
//	@Success		201		{object}	FontResponse
//	@Failure		400		{object}	ErrorResponse
//	@Failure		401		{object}	ErrorResponse
//	@Failure		409		{object}	ExistsErrorResponse
//	@Failure		422		{object}	ValidationErrorResponse
//	@Failure		500		{object}	ErrorResponse
//	@Security		SessionAuth
//	@Router			/fonts [post]
func (a *API) fontCreateHandler(w http.ResponseWriter, r *http.Request) {
	data, filename, ok := a.readUpload(w, r, maxFontUploadMB, allowedFontUploadTypes)
	if !ok {
		return
	}
	replace, ok := a.readReplace(w, r)
	if !ok {
		return
	}

	font, err := a.fontService.Create(r.Context(), filename, data, replace)
	if err != nil {
		a.respondError(w, r, err)
		return
	}

	a.writeJSON(w, r, http.StatusCreated, toFontResponse(font), nil)
}

// toFontResponse maps a font to its response.
func toFontResponse(f domain.Font) FontResponse {
	return FontResponse{
		Name:    f.Name,
		Family:  f.Family,
		Style:   f.Style,
		System:  f.System,
		Default: f.Default,
		Ascent:  f.Ascent,
		Descent: f.Descent,
	}
}

// fontDeleteHandler removes an uploaded font, unless a layout uses it.
//
//	@Summary		Delete font
//	@Description	Removes an uploaded font by name. A font that layouts use cannot be deleted (409) (Admin only).
//	@Tags			fonts
//	@Param			name	path	string	true	"Font name"
//	@Success		204
//	@Failure		401	{object}	ErrorResponse
//	@Failure		404	{object}	ErrorResponse
//	@Failure		409	{object}	InUseErrorResponse
//	@Failure		500	{object}	ErrorResponse
//	@Security		SessionAuth
//	@Router			/fonts/{name} [delete]
func (a *API) fontDeleteHandler(w http.ResponseWriter, r *http.Request) {
	if err := a.fontService.Delete(r.Context(), pathParam(r, "name")); err != nil {
		a.respondError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
