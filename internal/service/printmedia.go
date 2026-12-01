package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/barthjs/photopi/internal/apperr"
	"github.com/barthjs/photopi/internal/domain"
	"github.com/barthjs/photopi/internal/mailer/templates"
	"github.com/barthjs/photopi/internal/printer"
)

const (
	// mediaLowRemaining is the number of prints left on a roll from which the admin is alerted once.
	mediaLowRemaining = 15
	// printerMonitorInterval is how often the monitor reads the state of the queue.
	printerMonitorInterval = 30 * time.Second
)

// PrintMediaState is the count of the prints on the media roll.
type PrintMediaState struct {
	// Capacity is the number of prints per roll, 0 while the count is off.
	Capacity  int
	Printed   int
	Remaining int
	// Low marks a roll with few prints left, from which the admin is alerted.
	Low bool
}

// PrintStatus is the state of the configured printer and its media roll.
type PrintStatus struct {
	// Available is false while the print system does not know the queue, which leaves Printer empty.
	Available bool
	Printer   printer.QueueState
	Media     PrintMediaState
}

// Status returns the state of the configured queue and the count of its media roll,
// or apperr.ErrNotFound while printing is off.
func (s *PrintService) Status(ctx context.Context) (PrintStatus, error) {
	if !s.options.Enabled || s.options.PrinterName == "" {
		return PrintStatus{}, apperr.ErrNotFound
	}

	queue, err := s.printer.GetQueue(ctx, s.options.PrinterName)
	available := !errors.Is(err, printer.ErrQueueNotFound)
	if err != nil && available {
		return PrintStatus{}, fmt.Errorf("service: reading printer %q: %w", s.options.PrinterName, err)
	}

	printMedia, err := s.Media(ctx)
	if err != nil {
		return PrintStatus{}, err
	}

	return PrintStatus{
		Available: available,
		Printer:   queue,
		Media:     printMedia,
	}, nil
}

// Media returns the count of the prints on the media roll. Without a capacity, the count is off and zero.
func (s *PrintService) Media(ctx context.Context) (PrintMediaState, error) {
	if s.options.MediaCapacity <= 0 {
		return PrintMediaState{}, nil
	}

	stored, err := s.media.Get(ctx)
	if err != nil {
		return PrintMediaState{}, fmt.Errorf("service: reading the print count: %w", err)
	}

	return s.mediaState(stored), nil
}

// ResetMedia starts the count of a new media roll. Resetting twice leaves the same count.
func (s *PrintService) ResetMedia(ctx context.Context) error {
	s.mediaMu.Lock()
	defer s.mediaMu.Unlock()

	if err := s.media.Save(ctx, domain.PrintMedia{}); err != nil {
		return fmt.Errorf("service: resetting the print count: %w", err)
	}

	s.logger.Info().Msg("print media roll replaced")
	return nil
}

// countPrints adds pages to the count of the media roll and alerts the admin once when few prints are left.
// The alert goes out after the count is stored, so it is not sent again for the same roll.
func (s *PrintService) countPrints(ctx context.Context, pages int) error {
	if s.options.MediaCapacity <= 0 {
		return nil
	}

	s.mediaMu.Lock()
	defer s.mediaMu.Unlock()

	stored, err := s.media.Get(ctx)
	if err != nil {
		return fmt.Errorf("service: reading the print count: %w", err)
	}

	stored.Printed += pages
	state := s.mediaState(stored)
	alert := !stored.LowAlerted && state.Low
	if alert {
		stored.LowAlerted = true
	}

	if err := s.media.Save(ctx, stored); err != nil {
		return fmt.Errorf("service: storing the print count: %w", err)
	}

	if alert {
		s.sendAlert(ctx, printerAlertEmailData{
			Remaining: state.Remaining,
		})
	}
	return nil
}

// mediaState derives the prints left on the roll from the stored count. A roll never has fewer than none left.
func (s *PrintService) mediaState(stored domain.PrintMedia) PrintMediaState {
	remaining := max(s.options.MediaCapacity-stored.Printed, 0)
	return PrintMediaState{
		Capacity:  s.options.MediaCapacity,
		Printed:   stored.Printed,
		Remaining: remaining,
		Low:       remaining <= mediaLowRemaining,
	}
}

// RunMonitor reads the state of the configured queue until ctx ends and alerts the admin once the queue stops,
// also while no guest prints. It returns right away while printing is off.
func (s *PrintService) RunMonitor(ctx context.Context) {
	if !s.options.Enabled || s.options.PrinterName == "" {
		return
	}

	printer.Watch(ctx, s.printer, s.options.PrinterName, printerMonitorInterval,
		func(state printer.QueueState) { s.observeQueue(ctx, state) },
		func(err error) {
			s.logger.Error().Err(err).Str("printer", s.options.PrinterName).Msg("reading the printer queue failed")
		},
	)
}

// observeQueue alerts the admin once when the queue stops and arms the alert again once the queue prints.
func (s *PrintService) observeQueue(ctx context.Context, state printer.QueueState) {
	if state.Ready() {
		s.stopAlerted.Store(false)
		return
	}
	if s.stopAlerted.Swap(true) {
		return
	}

	s.logger.Warn().Str("printer", s.options.PrinterName).Strs("reasons", state.Reasons).Msg("printer queue stopped")
	s.sendAlert(ctx, printerAlertEmailData{
		Stopped: true,
		Reasons: strings.Join(state.Reasons, ", "),
	})
}

// printerAlertEmailData is the data the printer alert email template renders.
type printerAlertEmailData struct {
	AppName   string
	Locale    string
	EventName string
	Printer   string
	// Stopped selects the alert about the stopped queue, otherwise the alert is about the media roll.
	Stopped bool
	Reasons string
	// Remaining is the number of prints left on the roll.
	Remaining int
}

// sendAlert emails an alert about the printer to the admin, if an address is configured.
// A failed email is only logged, since the dashboard shows the same state.
func (s *PrintService) sendAlert(ctx context.Context, data printerAlertEmailData) {
	if s.options.AdminEmail == "" {
		return
	}

	data.AppName = s.options.AppName
	data.Locale = s.options.Language
	data.EventName = s.options.EventName
	data.Printer = s.options.PrinterName

	if err := s.mailer.Send(ctx, s.options.AdminEmail, templates.PrinterAlert, data); err != nil {
		s.logger.Error().Err(err).Str("printer", s.options.PrinterName).Bool("stopped", data.Stopped).Msg("sending the printer alert failed")
	}
}
