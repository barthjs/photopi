package api

import (
	"errors"
	"net/http"
)

// printerListHandler lists every queue of the print system.
//
//	@Summary		List printers
//	@Description	Lists every queue of the print system (Admin only).
//	@Tags			print
//	@Produce		json
//	@Success		200	{array}		PrinterResponse
//	@Failure		401	{object}	ErrorResponse
//	@Failure		500	{object}	ErrorResponse
//	@Security		SessionAuth
//	@Router			/print/printers [get]
func (a *API) printerListHandler(w http.ResponseWriter, r *http.Request) {
	printers, err := a.printService.ListPrinters(r.Context())
	if err != nil {
		a.respondError(w, r, err)
		return
	}

	response := make([]PrinterResponse, 0, len(printers))
	for _, p := range printers {
		response = append(response, PrinterResponse{
			Name:   p.Name,
			Status: string(p.Status),
		})
	}

	a.writeJSON(w, r, http.StatusOK, response, nil)
}

type PrinterResponse struct {
	Name   string `json:"name"`
	Status string `json:"status" enums:"idle,printing,stopped,holding"`
}

// paperSizeListHandler lists the page sizes the driver of a printer queue offers.
//
//	@Summary		List paper sizes
//	@Description	Lists the page sizes the driver of a printer queue offers, with their dimensions where the name reveals them (Admin only).
//	@Tags			print
//	@Produce		json
//	@Param			filter[printer]	query		string	true	"Printer queue"
//	@Success		200				{array}		PaperSizeResponse
//	@Failure		400				{object}	ErrorResponse
//	@Failure		401				{object}	ErrorResponse
//	@Failure		404				{object}	ErrorResponse
//	@Failure		500				{object}	ErrorResponse
//	@Security		SessionAuth
//	@Router			/print/paper-sizes [get]
func (a *API) paperSizeListHandler(w http.ResponseWriter, r *http.Request) {
	p := newQueryParser(r)
	printer := p.optionalString("filter[printer]")
	if p.err != nil {
		a.badRequestResponse(w, r, p.err)
		return
	}
	if printer == nil {
		a.badRequestResponse(w, r, errors.New("missing query parameter filter[printer]"))
		return
	}

	sizes, err := a.printService.ListPaperSizes(r.Context(), *printer)
	if err != nil {
		a.respondError(w, r, err)
		return
	}

	response := make([]PaperSizeResponse, 0, len(sizes))
	for _, size := range sizes {
		response = append(response, PaperSizeResponse{
			Name:     size.Name,
			WidthMM:  size.WidthMM,
			HeightMM: size.HeightMM,
			Default:  size.Default,
		})
	}

	a.writeJSON(w, r, http.StatusOK, response, nil)
}

type PaperSizeResponse struct {
	// Name is the PageSize the driver expects.
	Name string `json:"name"`
	// WidthMM and HeightMM are 0 if the name does not reveal the size.
	WidthMM  float64 `json:"widthMM"`
	HeightMM float64 `json:"heightMM"`
	// Default marks the size the queue prints on without a paper size.
	Default bool `json:"default"`
}

// printStatusGetHandler reports the state of the configured printer queue and the count of its media roll.
//
//	@Summary		Get print status
//	@Description	Reports the state of the configured printer queue with the reasons and supply levels its driver reports, and the prints left on the media roll. Fails with 404 while printing is off (Admin only).
//	@Tags			print
//	@Produce		json
//	@Success		200	{object}	PrintStatusResponse
//	@Failure		401	{object}	ErrorResponse
//	@Failure		404	{object}	ErrorResponse
//	@Failure		500	{object}	ErrorResponse
//	@Security		SessionAuth
//	@Router			/print/status [get]
func (a *API) printStatusGetHandler(w http.ResponseWriter, r *http.Request) {
	status, err := a.printService.Status(r.Context())
	if err != nil {
		a.respondError(w, r, err)
		return
	}

	reasons := status.Printer.Reasons
	if reasons == nil {
		reasons = []string{}
	}
	markers := make([]PrinterMarkerResponse, 0, len(status.Printer.Markers))
	for _, marker := range status.Printer.Markers {
		var level *int
		if marker.Level >= 0 {
			level = &marker.Level
		}
		markers = append(markers, PrinterMarkerResponse{
			Name:  marker.Name,
			Level: level,
		})
	}

	queueStatus := string(status.Printer.Status)
	if !status.Available {
		queueStatus = "unavailable"
	}

	a.writeJSON(w, r, http.StatusOK, PrintStatusResponse{
		PrinterName:   a.printService.PrinterName(),
		Status:        queueStatus,
		Accepting:     status.Printer.Accepting,
		Reasons:       reasons,
		Markers:       markers,
		MediaCapacity: status.Media.Capacity,
		MediaPrinted:  status.Media.Printed,
		MediaLeft:     status.Media.Remaining,
		MediaLow:      status.Media.Low,
	}, nil)
}

type PrintStatusResponse struct {
	PrinterName string `json:"printerName"`
	// Status is unavailable while the print system does not know the queue.
	Status string `json:"status" enums:"idle,printing,stopped,holding,unavailable"`
	// Accepting is false while the queue rejects new jobs.
	Accepting bool `json:"accepting"`
	// Reasons are the IPP printer-state-reasons, such as media-empty-error.
	Reasons []string                `json:"reasons"`
	Markers []PrinterMarkerResponse `json:"markers"`
	// MediaCapacity is the number of prints per media roll, 0 while the count is off.
	MediaCapacity int `json:"mediaCapacity"`
	MediaPrinted  int `json:"mediaPrinted"`
	MediaLeft     int `json:"mediaLeft"`
	// MediaLow marks a roll with few prints left.
	MediaLow bool `json:"mediaLow"`
}

type PrinterMarkerResponse struct {
	Name string `json:"name"`
	// Level is the share left in percent, null if the printer does not report it.
	Level *int `json:"level"`
}

type PrintTestRequest struct {
	PrinterName string `json:"printerName" validate:"required"`
}

// printTestHandler verifies that the submitted printer queue exists and is not disabled,
// without submitting anything to print, so testing a printer never wastes paper.
//
//	@Summary		Test printer
//	@Description	Verifies that the submitted printer queue exists and prints new jobs, without printing anything (Admin only).
//	@Tags			print
//	@Accept			json
//	@Produce		json
//	@Param			request	body		PrintTestRequest	true	"Printer to test"
//	@Success		200		{object}	ConfigTestResponse
//	@Failure		401		{object}	ErrorResponse
//	@Failure		422		{object}	ValidationErrorResponse
//	@Security		SessionAuth
//	@Router			/print/test [post]
func (a *API) printTestHandler(w http.ResponseWriter, r *http.Request) {
	req, ok := a.decodeJSON[PrintTestRequest](w, r)
	if !ok {
		return
	}

	ok, message := a.printService.TestConnection(r.Context(), req.PrinterName)
	a.writeJSON(w, r, http.StatusOK, ConfigTestResponse{
		OK:      ok,
		Message: message,
	}, nil)
}

type PrintResumeRequest struct {
	PrinterName string `json:"printerName" validate:"required"`
}

// printResumeHandler enables a printer queue again and releases its held jobs.
//
//	@Summary		Resume printer
//	@Description	Enables a printer queue again and releases its held jobs, for example after the printer stopped it because of an error (Admin only).
//	@Tags			print
//	@Accept			json
//	@Param			request	body	PrintResumeRequest	true	"Printer to resume"
//	@Success		204
//	@Failure		401	{object}	ErrorResponse
//	@Failure		404	{object}	ErrorResponse
//	@Failure		422	{object}	ValidationErrorResponse
//	@Failure		500	{object}	ErrorResponse
//	@Security		SessionAuth
//	@Router			/print/resume [post]
func (a *API) printResumeHandler(w http.ResponseWriter, r *http.Request) {
	req, ok := a.decodeJSON[PrintResumeRequest](w, r)
	if !ok {
		return
	}

	if err := a.printService.Resume(r.Context(), req.PrinterName); err != nil {
		a.respondError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

type PrintCancelRequest struct {
	PrinterName string `json:"printerName" validate:"required"`
}

// printCancelHandler cancels every job of a printer queue.
//
//	@Summary		Cancel print jobs
//	@Description	Cancels every job of a printer queue (Admin only).
//	@Tags			print
//	@Accept			json
//	@Param			request	body	PrintCancelRequest	true	"Printer whose jobs to cancel"
//	@Success		204
//	@Failure		401	{object}	ErrorResponse
//	@Failure		404	{object}	ErrorResponse
//	@Failure		422	{object}	ValidationErrorResponse
//	@Failure		500	{object}	ErrorResponse
//	@Security		SessionAuth
//	@Router			/print/cancel [post]
func (a *API) printCancelHandler(w http.ResponseWriter, r *http.Request) {
	req, ok := a.decodeJSON[PrintCancelRequest](w, r)
	if !ok {
		return
	}

	if err := a.printService.Cancel(r.Context(), req.PrinterName); err != nil {
		a.respondError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// printMediaResetHandler records that a new media roll is in the printer, which starts the count of its prints.
//
//	@Summary		Reset print media
//	@Description	Records that a new media roll is in the printer and starts the count of its prints again (Admin only).
//	@Tags			print
//	@Success		204
//	@Failure		401	{object}	ErrorResponse
//	@Failure		500	{object}	ErrorResponse
//	@Security		SessionAuth
//	@Router			/print/media/reset [post]
func (a *API) printMediaResetHandler(w http.ResponseWriter, r *http.Request) {
	if err := a.printService.ResetMedia(r.Context()); err != nil {
		a.respondError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
