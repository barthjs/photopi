package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/v2"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/rs/zerolog"
	"golang.org/x/sync/singleflight"

	"github.com/barthjs/photopi/internal/apperr"
	"github.com/barthjs/photopi/internal/collage"
	"github.com/barthjs/photopi/internal/domain"
	"github.com/barthjs/photopi/internal/mailer"
	"github.com/barthjs/photopi/internal/media"
	"github.com/barthjs/photopi/internal/printer"
	"github.com/barthjs/photopi/internal/store"
)

const (
	// renderDPI is the resolution of the collage pages, the usual resolution of photo printers.
	renderDPI = 300
	// jobTrackInterval is how often the queue is read while a job of a guest is followed.
	jobTrackInterval = 2 * time.Second
	// maxPendingPrintJobs is the number of jobs a queue may hold before a new print is refused,
	// so guests do not stack up prints behind a stuck or slow printer.
	maxPendingPrintJobs = 3
	// collageRenderTimeout bounds one shared rendering of the collage of a run.
	collageRenderTimeout = 2 * time.Minute
	// layoutHashLength is the number of hex characters of the layout hash in a collage file name.
	layoutHashLength = 8
	// collageQuality is the JPEG quality of a rendered collage page.
	collageQuality = 90
)

// ErrPrintQueueUnavailable means the printer queue cannot take a job right now.
var ErrPrintQueueUnavailable = errors.New("service: the printer queue does not accept jobs")

// PrintOptions holds the settings of a PrintService.
type PrintOptions struct {
	Enabled bool
	// PrinterName is the queue of the print system, see printer.Printer.
	PrinterName string
	// Layout is the name of the layout that composes print and share collages.
	Layout string
	// PaperSize is the page size of the driver every job asks for, empty for the default of the queue.
	PaperSize string
	// MediaCapacity is the number of prints per media roll, 0 turns the count of the prints left off.
	MediaCapacity int
	// EventName is drawn onto collages that carry branding and names the folder of the collages.
	EventName string
	// FilePrefix starts the file name of every collage, like the captures of a run.
	FilePrefix string
	// AdminEmail receives the alerts about the printer, empty for none.
	AdminEmail string
	// AppName and Language select the sender name and the language of the alerts.
	AppName  string
	Language string
}

// PrintService renders collages of runs and prints them.
type PrintService struct {
	logger    zerolog.Logger
	options   PrintOptions
	printer   printer.Printer
	mailer    *mailer.Mailer
	runs      *store.RunStore
	captures  *store.CaptureStore
	collages  *store.CollageStore
	layouts   *store.LayoutStore
	media     *store.PrintMediaStore
	eventSlug string

	// renders lets concurrent print, mail, and cloud requests of one run share a single rendering.
	renders singleflight.Group
	jobs    *runJobs
	// mediaMu serializes the updates of the print count, since prints of several runs finish concurrently.
	mediaMu sync.Mutex
	// stopAlerted records that the alert about the stopped queue went out, until the queue prints again.
	stopAlerted atomic.Bool
}

// NewPrintService creates a PrintService.
func NewPrintService(
	logger zerolog.Logger,
	options PrintOptions,
	printService printer.Printer,
	mailService *mailer.Mailer,
	runs *store.RunStore,
	captures *store.CaptureStore,
	collages *store.CollageStore,
	layouts *store.LayoutStore,
	printMedia *store.PrintMediaStore,
) *PrintService {
	return &PrintService{
		logger:    logger,
		options:   options,
		printer:   printService,
		mailer:    mailService,
		runs:      runs,
		captures:  captures,
		collages:  collages,
		layouts:   layouts,
		media:     printMedia,
		eventSlug: slugify(options.EventName),
		jobs:      newRunJobs(),
	}
}

// Get returns the state of the latest print of a run, found is false if no print was started for it.
func (s *PrintService) Get(run int) (state JobState, found bool) {
	return s.jobs.get(run)
}

// Enabled reports whether physical printing is turned on in the configuration.
func (s *PrintService) Enabled() bool {
	return s.options.Enabled
}

// PrinterName returns the queue the running service prints on.
func (s *PrintService) PrinterName() string {
	return s.options.PrinterName
}

// Layout returns the layout the running service prints with.
func (s *PrintService) Layout() string {
	return s.options.Layout
}

// RenderCollage composes the captures of run onto the pages of the configured layout
// and returns the storage path of each rendered page in order.
// The pages are cached until the layout changes, so every share reuses them.
func (s *PrintService) RenderCollage(ctx context.Context, run int) ([]string, error) {
	layout, err := s.layout(ctx)
	if err != nil {
		return nil, err
	}

	return s.renderCollage(ctx, run, *layout)
}

// CountPreviewPages returns the number of collage pages a print of run has, rendering them like RenderCollage.
func (s *PrintService) CountPreviewPages(ctx context.Context, run int) (int, error) {
	paths, err := s.RenderCollage(ctx, run)
	if err != nil {
		return 0, err
	}

	return len(paths), nil
}

// GetPreview returns one collage page of run as a JPEG, counted from 1,
// or apperr.ErrNotFound for a page the print does not have.
func (s *PrintService) GetPreview(ctx context.Context, run, page int) ([]byte, error) {
	paths, err := s.RenderCollage(ctx, run)
	if err != nil {
		return nil, err
	}
	if page < 1 || page > len(paths) {
		return nil, apperr.ErrNotFound
	}

	return s.runs.GetFile(ctx, paths[page-1])
}

// filledPage is a page of a layout that at least one capture of a run reaches.
type filledPage struct {
	index int
	// slots are the slots of the page that receive a capture.
	slots []domain.LayoutSlot
	// firstCapture is the index of the capture that fills the first slot.
	firstCapture int
}

// Begin marks the print of a run as pending and reports whether the caller should start it,
// which is false while a print of the run is already in flight.
func (s *PrintService) Begin(run int) bool {
	return s.jobs.begin(run)
}

// Print renders the collage pages of run, submits them to the configured queue as one PDF job
// and follows the job until it leaves the queue, recording each state for Get.
// A job still queued when ctx ends keeps its last state, since the print system prints it once the printer is ready.
func (s *PrintService) Print(ctx context.Context, run int) error {
	jobID, err := s.submit(ctx, run)
	if err != nil {
		s.jobs.set(run, printJobState(err))
		return err
	}
	s.jobs.set(run, JobState{
		Status: JobPrinting,
	})

	err = printer.Follow(ctx, s.printer, s.options.PrinterName, jobID, jobTrackInterval, func(status printer.JobStatus, queue printer.QueueState) {
		s.jobs.set(run, JobState{
			Status: jobStatusOf(status),
		})
		if status != printer.JobDone {
			s.observeQueue(ctx, queue)
		}
	})
	if err != nil {
		return fmt.Errorf("service: following print job %q of run %d: %w", jobID, run, err)
	}
	return nil
}

// submit renders the collage pages of run, submits them as one PDF job, counts the printed pages
// and returns the job ID that the print system reports.
func (s *PrintService) submit(ctx context.Context, run int) (string, error) {
	if !s.options.Enabled {
		return "", errors.New("service: printing is not enabled")
	}
	if s.options.PrinterName == "" {
		return "", errors.New("service: no printer configured")
	}

	if err := s.CheckQueue(ctx); err != nil {
		return "", err
	}

	layout, err := s.layout(ctx)
	if err != nil {
		return "", err
	}

	renderedPaths, err := s.renderCollage(ctx, run, *layout)
	if err != nil {
		return "", fmt.Errorf("service: rendering collage for run %d: %w", run, err)
	}

	pages := make([][]byte, 0, len(renderedPaths))
	for _, renderedPath := range renderedPaths {
		data, err := s.runs.GetFile(ctx, renderedPath)
		if err != nil {
			return "", fmt.Errorf("service: reading collage %q: %w", renderedPath, err)
		}
		pages = append(pages, data)
	}

	document, err := printer.PDFFromJPEGs(pages, layout.Paper.WidthMM, layout.Paper.HeightMM)
	if err != nil {
		return "", fmt.Errorf("service: building print document for run %d: %w", run, err)
	}

	jobID, err := s.printer.Submit(ctx, s.options.PrinterName, document, printer.SubmitOptions{
		PaperSize: s.options.PaperSize,
		Fill:      true,
	})
	if err != nil {
		return "", fmt.Errorf("service: submitting print job for run %d: %w", run, err)
	}

	s.logger.Info().Int("run", run).Str("printer", s.options.PrinterName).Str("job", jobID).Int("pages", len(pages)).Msg("print job submitted")

	// The job is in the queue already, so a failed count must not fail the print of the guest
	if err := s.countPrints(ctx, len(pages)); err != nil {
		s.logger.Error().Err(err).Int("run", run).Msg("counting the prints of the media roll failed")
	}

	return jobID, nil
}

// jobStatusOf maps the state of a job of the print system onto the state reported to the guest.
func jobStatusOf(status printer.JobStatus) JobStatus {
	switch status {
	case printer.JobPrinting:
		return JobPrinting
	case printer.JobWaiting:
		return JobWaiting
	case printer.JobDone:
		return JobDone
	default:
		return JobPrinting
	}
}

// layout returns the configured layout, or apperr.ErrNotFound if it does not exist
// or its ID cannot address a layout file.
func (s *PrintService) layout(ctx context.Context) (*domain.Layout, error) {
	layout, err := s.layouts.Get(ctx, s.options.Layout)
	if errors.Is(err, store.ErrInvalidName) {
		return nil, apperr.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("service: loading layout %q: %w", s.options.Layout, err)
	}
	return layout, nil
}

// renderCollage renders the collage of run with layout once for all concurrent callers of the run.
// The shared rendering ignores the cancellation of the first caller, so it cannot fail the other callers.
func (s *PrintService) renderCollage(ctx context.Context, run int, layout domain.Layout) ([]string, error) {
	result, err, _ := s.renders.Do(strconv.Itoa(run), func() (any, error) {
		renderCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), collageRenderTimeout)
		defer cancel()

		return s.collagePages(renderCtx, run, layout)
	})
	if err != nil {
		return nil, err
	}

	paths, ok := result.([]string)
	if !ok {
		return nil, fmt.Errorf("service: unexpected collage result %T", result)
	}
	return paths, nil
}

// collagePages returns the cached pages of run for layout, or renders all of them again if any is missing,
// after removing the collages that older layouts left behind.
func (s *PrintService) collagePages(ctx context.Context, run int, layout domain.Layout) ([]string, error) {
	capturePaths, err := s.captures.ListByRun(ctx, run, false)
	if err != nil {
		return nil, fmt.Errorf("service: listing run %d captures: %w", run, err)
	}
	if len(capturePaths) == 0 {
		return nil, apperr.ErrNotFound
	}

	hash, err := layoutHash(layout, s.options.EventName)
	if err != nil {
		return nil, err
	}

	pages := filledPages(layout, len(capturePaths))
	if len(pages) == 0 {
		return nil, fmt.Errorf("service: layout %q has no slot to fill", layout.Name)
	}

	collages := make([]domain.Collage, 0, len(pages))
	renderedPaths := make([]string, 0, len(pages))
	for _, page := range pages {
		pageCollage := domain.Collage{
			Event:      s.eventSlug,
			Prefix:     s.options.FilePrefix,
			Run:        run,
			Page:       page.index,
			LayoutHash: hash,
		}
		collages = append(collages, pageCollage)
		renderedPaths = append(renderedPaths, s.collages.Path(pageCollage))
	}

	cached, err := s.collages.Exists(ctx, collages)
	if err != nil {
		return nil, fmt.Errorf("service: checking collage cache for run %d: %w", run, err)
	}
	if cached {
		return renderedPaths, nil
	}

	if err := s.collages.Delete(ctx, run); err != nil {
		return nil, fmt.Errorf("service: removing old collages of run %d: %w", run, err)
	}

	renderer, err := collage.New(collage.Options{
		WidthMM:  layout.Paper.WidthMM,
		HeightMM: layout.Paper.HeightMM,
		DPI:      renderDPI,
		Caption:  s.caption(layout.Branding),
	})
	if err != nil {
		return nil, fmt.Errorf("service: preparing collage of layout %q: %w", layout.Name, err)
	}
	defer renderer.Close()

	for i, page := range pages {
		photos := make([]collage.Photo, 0, len(page.slots))
		for slotIndex, slot := range page.slots {
			capturePath := capturePaths[page.firstCapture+slotIndex]
			data, err := s.runs.GetFile(ctx, capturePath)
			if err != nil {
				return nil, fmt.Errorf("service: reading %q: %w", capturePath, err)
			}
			photos = append(photos, collage.Photo{
				Rect: collage.Rect{
					X: slot.X,
					Y: slot.Y,
					W: slot.W,
					H: slot.H,
				},
				Data: data,
			})
		}

		canvas, err := renderer.Render(ctx, photos)
		if err != nil {
			return nil, fmt.Errorf("service: rendering collage for run %d page %d: %w", run, page.index, err)
		}

		encoded, err := media.EncodeJPEG(canvas, collageQuality)
		if err != nil {
			return nil, fmt.Errorf("service: encoding collage for run %d page %d: %w", run, page.index, err)
		}

		if err := s.collages.Create(ctx, collages[i], encoded); err != nil {
			return nil, err
		}
	}

	return renderedPaths, nil
}

// caption returns the caption the branding of a layout draws, with the event name and the date filled in,
// or nil without branding.
func (s *PrintService) caption(branding domain.LayoutBranding) *collage.Caption {
	if !branding.Enabled {
		return nil
	}

	sizePt := branding.FontSizePt
	if sizePt <= 0 {
		sizePt = domain.DefaultBrandingFontSizePt
	}

	return &collage.Caption{
		Text:        strings.NewReplacer("{{eventName}}", s.options.EventName, "{{date}}", time.Now().Format("02.01.2006")).Replace(branding.Template),
		X:           branding.X,
		Y:           branding.Y,
		RotationDeg: branding.RotationDeg,
		SizePt:      sizePt,
		Color:       branding.Color,
	}
}

// layoutHash returns a short hash of the layout and the event name its caption shows,
// which keys the collage cache, so a changed layout or event name renders new pages.
func layoutHash(layout domain.Layout, eventName string) (string, error) {
	data, err := json.Marshal(layout)
	if err != nil {
		return "", fmt.Errorf("service: hashing layout %q: %w", layout.Name, err)
	}

	sum := sha256.New()
	_, _ = sum.Write(data)
	_, _ = sum.Write([]byte{0})
	_, _ = sum.Write([]byte(eventName))
	return hex.EncodeToString(sum.Sum(nil))[:layoutHashLength], nil
}

// filledPages distributes captures over the pages of layout in order and leaves out pages without a capture.
func filledPages(layout domain.Layout, captures int) []filledPage {
	var pages []filledPage
	next := 0
	for index, page := range layout.Pages {
		if next >= captures {
			break
		}

		count := min(len(page.Slots), captures-next)
		if count == 0 {
			continue
		}

		pages = append(pages, filledPage{
			index:        index,
			slots:        page.Slots[:count],
			firstCapture: next,
		})
		next += count
	}

	return pages
}

// printJobState maps the outcome of a print onto the state reported to the guest.
func printJobState(err error) JobState {
	if err == nil {
		return JobState{
			Status: JobDone,
		}
	}
	if errors.Is(err, ErrPrintQueueUnavailable) {
		return JobState{
			Status: JobFailed,
			Reason: JobReasonQueueUnavailable,
		}
	}
	return JobState{
		Status: JobFailed,
		Reason: JobReasonFailed,
	}
}

// ListPrinters returns every queue of the print system. No queue gives an empty list, not an error.
func (s *PrintService) ListPrinters(ctx context.Context) ([]printer.Queue, error) {
	queues, err := s.printer.ListQueues(ctx)
	if err != nil {
		return nil, fmt.Errorf("service: listing printers: %w", err)
	}
	return queues, nil
}

// TestConnection reports whether printerName is a queue that prints new jobs, without printing anything.
func (s *PrintService) TestConnection(ctx context.Context, printerName string) (ok bool, message string) {
	if printerName == "" {
		return false, "no printer selected"
	}

	state, err := s.printer.GetQueue(ctx, printerName)
	if errors.Is(err, printer.ErrQueueNotFound) {
		return false, fmt.Sprintf("printer %q not found", printerName)
	}
	if err != nil {
		return false, err.Error()
	}
	if !state.Accepting {
		return false, fmt.Sprintf("printer %q rejects new jobs", printerName)
	}
	if !state.Ready() {
		return false, fmt.Sprintf("printer %q is %s", printerName, state.Status)
	}

	return true, fmt.Sprintf("printer %q is %s", printerName, state.Status)
}

// CheckQueue returns ErrPrintQueueUnavailable if the configured queue cannot take a job right now.
func (s *PrintService) CheckQueue(ctx context.Context) error {
	name := s.options.PrinterName

	state, err := s.printer.GetQueue(ctx, name)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrPrintQueueUnavailable, err)
	}
	if !state.Ready() {
		return fmt.Errorf("%w: printer %q is %s", ErrPrintQueueUnavailable, name, state.Status)
	}

	jobs, err := s.printer.ListJobs(ctx, name)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrPrintQueueUnavailable, err)
	}
	if len(jobs) > maxPendingPrintJobs {
		return fmt.Errorf("%w: printer %q holds %d jobs", ErrPrintQueueUnavailable, name, len(jobs))
	}

	return nil
}

// ListPaperSizes returns the page sizes the driver of a queue offers, or apperr.ErrNotFound for an unknown queue.
func (s *PrintService) ListPaperSizes(ctx context.Context, printerName string) ([]printer.PaperSize, error) {
	sizes, err := s.printer.ListPaperSizes(ctx, printerName)
	if err != nil {
		return nil, queueError("listing the paper sizes", printerName, err)
	}
	return sizes, nil
}

// Resume enables a queue again and releases its held jobs, or returns apperr.ErrNotFound for an unknown queue.
func (s *PrintService) Resume(ctx context.Context, printerName string) error {
	if err := s.printer.Resume(ctx, printerName); err != nil {
		return queueError("resuming", printerName, err)
	}

	s.logger.Info().Str("printer", printerName).Msg("printer queue resumed")
	return nil
}

// Cancel cancels every job of a queue, or returns apperr.ErrNotFound for an unknown queue.
func (s *PrintService) Cancel(ctx context.Context, printerName string) error {
	if err := s.printer.Cancel(ctx, printerName); err != nil {
		return queueError("canceling the jobs of", printerName, err)
	}

	s.logger.Info().Str("printer", printerName).Msg("printer jobs canceled")
	return nil
}

// queueError maps a queue the print system does not know onto apperr.ErrNotFound and wraps any other error.
func queueError(action, printerName string, err error) error {
	if errors.Is(err, printer.ErrQueueNotFound) {
		return apperr.ErrNotFound
	}
	return fmt.Errorf("service: %s printer %q: %w", action, printerName, err)
}
