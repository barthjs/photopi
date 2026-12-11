package api

import (
	"net/http"
	"path"
	"strings"

	"github.com/barthjs/photopi/internal/domain"
	"github.com/barthjs/photopi/internal/media"
	"github.com/barthjs/photopi/internal/service"
)

const (
	maxAssetUploadMB = 10
)

var (
	allowedAssetUploadTypes = []string{
		"image/png",
		"image/jpeg",
	}
	// assetUploadRules are the formats and the resolution bounds of an uploaded asset.
	assetUploadRules = imageRules{
		Formats: []media.ImageFormat{
			media.ImageFormatPNG,
			media.ImageFormatJPEG,
		},
		MaxEdge: service.MaxCaptureEdge,
	}
)

// assetListHandler lists the uploaded images the layouts can show.
//
//	@Summary		List assets
//	@Description	Lists the uploaded images the layouts can show, with their size (Admin only).
//	@Tags			assets
//	@Produce		json
//	@Success		200	{array}		AssetResponse
//	@Failure		401	{object}	ErrorResponse
//	@Failure		500	{object}	ErrorResponse
//	@Security		SessionAuth
//	@Router			/assets [get]
func (a *API) assetListHandler(w http.ResponseWriter, r *http.Request) {
	assets, err := a.assetService.List(r.Context())
	if err != nil {
		a.respondError(w, r, err)
		return
	}

	response := make([]AssetResponse, 0, len(assets))
	for _, asset := range assets {
		response = append(response, toAssetResponse(asset))
	}

	a.writeJSON(w, r, http.StatusOK, response, nil)
}

type AssetResponse struct {
	Name string `json:"name"`
	// Width and Height are the size of the image in pixels.
	Width  int `json:"width"`
	Height int `json:"height"`
}

// assetGetHandler returns the file of an asset.
//
//	@Summary		Get asset
//	@Description	Returns the file of an uploaded image by name (Admin only).
//	@Tags			assets
//	@Produce		image/png,image/jpeg
//	@Param			name	path	string	true	"Asset filename"
//	@Success		200
//	@Failure		401	{object}	ErrorResponse
//	@Failure		404	{object}	ErrorResponse
//	@Failure		500	{object}	ErrorResponse
//	@Security		SessionAuth
//	@Router			/assets/{name} [get]
func (a *API) assetGetHandler(w http.ResponseWriter, r *http.Request) {
	name := pathParam(r, "name")

	data, err := a.assetService.Get(r.Context(), name)
	if err != nil {
		a.respondError(w, r, err)
		return
	}

	contentType := "image/jpeg"
	if strings.EqualFold(path.Ext(name), ".png") {
		contentType = "image/png"
	}
	writeDownloadHeaders(w, contentType, name)
	_, _ = w.Write(data)
}

// assetCreateHandler stores an uploaded PNG or JPEG as an asset.
//
//	@Summary		Create asset
//	@Description	Stores an uploaded PNG or JPEG as an image the layouts can show. An image of the same name is only replaced with replace, otherwise the request fails with 409 (Admin only).
//	@Tags			assets
//	@Accept			multipart/form-data
//	@Produce		json
//	@Param			replace	query		bool	false	"Replace an image of the same name"
//	@Success		201		{object}	AssetResponse
//	@Failure		400		{object}	ErrorResponse
//	@Failure		401		{object}	ErrorResponse
//	@Failure		409		{object}	ExistsErrorResponse
//	@Failure		422		{object}	ValidationErrorResponse
//	@Failure		500		{object}	ErrorResponse
//	@Security		SessionAuth
//	@Router			/assets [post]
func (a *API) assetCreateHandler(w http.ResponseWriter, r *http.Request) {
	data, filename, ok := a.readImageUpload(w, r, maxAssetUploadMB, allowedAssetUploadTypes, assetUploadRules)
	if !ok {
		return
	}
	replace, ok := a.readReplace(w, r)
	if !ok {
		return
	}

	asset, err := a.assetService.Create(r.Context(), filename, data, replace)
	if err != nil {
		a.respondError(w, r, err)
		return
	}

	a.writeJSON(w, r, http.StatusCreated, toAssetResponse(asset), nil)
}

// toAssetResponse maps an asset to its response.
func toAssetResponse(asset domain.Asset) AssetResponse {
	return AssetResponse{
		Name:   asset.Name,
		Width:  asset.Width,
		Height: asset.Height,
	}
}

// assetDeleteHandler removes an asset, unless a layout uses it.
//
//	@Summary		Delete asset
//	@Description	Removes an uploaded image by name. An image that layouts use cannot be deleted (409) (Admin only).
//	@Tags			assets
//	@Param			name	path	string	true	"Asset filename"
//	@Success		204
//	@Failure		401	{object}	ErrorResponse
//	@Failure		404	{object}	ErrorResponse
//	@Failure		409	{object}	InUseErrorResponse
//	@Failure		500	{object}	ErrorResponse
//	@Security		SessionAuth
//	@Router			/assets/{name} [delete]
func (a *API) assetDeleteHandler(w http.ResponseWriter, r *http.Request) {
	if err := a.assetService.Delete(r.Context(), pathParam(r, "name")); err != nil {
		a.respondError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
