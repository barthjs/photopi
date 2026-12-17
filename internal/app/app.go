// Package app assembles the application from its configuration. New builds the whole application,
// and the entry point and the feature tests both use it, so they run the same wiring.
// Deps replaces the parts a test cannot use. Commands that need only some parts use the building blocks New is made of.
package app

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/rs/zerolog"
	"golang.org/x/sync/errgroup"

	"github.com/barthjs/photopi/internal/api"
	"github.com/barthjs/photopi/internal/camera"
	"github.com/barthjs/photopi/internal/config"
	"github.com/barthjs/photopi/internal/config/structconf"
	"github.com/barthjs/photopi/internal/domain"
	"github.com/barthjs/photopi/internal/health"
	"github.com/barthjs/photopi/internal/mailer"
	"github.com/barthjs/photopi/internal/media"
	"github.com/barthjs/photopi/internal/printer"
	"github.com/barthjs/photopi/internal/scheduler"
	"github.com/barthjs/photopi/internal/sdnotify"
	"github.com/barthjs/photopi/internal/server"
	"github.com/barthjs/photopi/internal/service"
	"github.com/barthjs/photopi/internal/share"
	"github.com/barthjs/photopi/internal/store"
	"github.com/barthjs/photopi/internal/ws"
	"github.com/barthjs/photopi/web"
)

const (
	// defaultFontFamily is the family of the fonts that come with the application that new texts start with,
	// see the bundled fonts in web/vite.config.ts.
	defaultFontFamily = "Montserrat"
	// rateLimitCleanupInterval is how often expired rate limit entries are removed.
	rateLimitCleanupInterval = 15 * time.Minute
	// sessionCleanupInterval is how often expired sessions are removed.
	sessionCleanupInterval = 15 * time.Minute
)

// Deps holds what New cannot derive from the configuration, where Stop is required
// and a zero field selects the production default.
type Deps struct {
	// ConfigFilePath is where a saved configuration is written, empty if no config file was found.
	ConfigFilePath string
	// ConfigSources reports by JSON path where each setting was loaded from, see structconf.PathSources.
	ConfigSources map[string]structconf.Source
	// NoServer runs the application without its HTTP server, for a caller that serves the handler itself.
	NoServer bool
	// Notifier replaces the notifier of systemd that New builds from the environment.
	Notifier *sdnotify.Notifier
	// OnUpdated runs once a newer release is installed, to restart into it.
	OnUpdated func()
	// Stop ends the application.
	Stop context.CancelFunc
	// Version is reported by the health endpoints and the public metadata.
	Version string

	// Camera replaces the camera selected by the configuration.
	Camera camera.Camera
	// CloudProvider replaces the cloud share provider selected by the configuration.
	CloudProvider share.Provider
	// Commands replaces the runner of external programs.
	Commands service.CommandRunner
	// PrintRunner replaces the runner of the programs of the CUPS print system.
	PrintRunner printer.Runner
	// MailTransport replaces the transport selected by the mail driver.
	MailTransport mailer.Transport
	// Storage replaces the storage selected by the configuration.
	Storage media.Storage
	// BundledFonts replaces the fonts that come with the application, see web.Fonts.
	BundledFonts fs.FS
	// SystemFontDirs replaces the folders the fonts of the operating system are read from, see store.SystemFontDirs.
	SystemFontDirs []string
	// Updater installs newer releases. Nil builds one for Version, see NewUpdater.
	Updater service.Updater
}

// App is the assembled application.
type App struct {
	handler http.Handler
	// server serves the application, nil for a caller that serves the handler itself.
	server *server.Server
	// local runs the cleanups of the stores in the memory of the process.
	local *scheduler.Runner
	// notifier reports the start, the stop, and the liveness of the process to systemd.
	notifier *sdnotify.Notifier

	hub            *ws.Hub
	captureService *service.CaptureService
	printService   *service.PrintService
	shareService   *service.ShareService

	// requests tracks the work the requests start in the background, so Run waits for it before it returns.
	requests sync.WaitGroup
}

// New assembles the application without starting background work, see Run.
func New(ctx context.Context, logger zerolog.Logger, cfg config.Config, deps Deps) (*App, error) {
	if deps.Stop == nil {
		return nil, errors.New("Deps.Stop is required")
	}
	a := &App{}

	in, err := a.newInfra(logger, cfg, deps)
	if err != nil {
		return nil, err
	}
	a.local = scheduler.New(logger)
	a.local.Add(memoryTasks(in)...)
	a.notifier = deps.Notifier
	if a.notifier == nil {
		a.notifier = sdnotify.New(logger, sdnotify.OptionsFromEnv(os.Getenv, os.Getpid()))
	}
	var routes *api.API
	a.hub = ws.New(logger, func() ([][]byte, error) { return realtimeSnapshot(deps.Version, routes, in.Health) })
	bundledFonts := deps.BundledFonts
	if bundledFonts == nil {
		bundledFonts = web.Fonts()
	}
	systemFontDirs := deps.SystemFontDirs
	if systemFontDirs == nil {
		systemFontDirs = store.SystemFontDirs()
	}
	stores := NewStores(in.Storage, bundledFonts, systemFontDirs)

	shareSigningKey, err := selfShareSigningKey(cfg.App.Secret)
	if err != nil {
		return nil, err
	}

	captureService := service.NewCaptureService(logger, captureOptions(cfg.Capture, cfg.Camera), stores.Run, stores.Capture, stores.Overlay)
	a.captureService = captureService

	layoutService := service.NewLayoutService(stores.Layout, stores.Font, stores.Asset)
	if err := layoutService.EnsureDefaults(ctx, in.Bundle, string(cfg.App.Language)); err != nil {
		return nil, fmt.Errorf("seeding default print layouts: %w", err)
	}

	printService := service.NewPrintService(
		logger,
		printOptions(cfg),
		in.Printer,
		in.Mailer,
		stores.Run,
		stores.Capture,
		stores.Collage,
		stores.Layout,
		stores.Font,
		stores.Asset,
		stores.PrintMedia,
	)
	a.printService = printService
	shareService := service.NewShareService(
		logger,
		shareOptions(cfg, shareSigningKey),
		in.Mailer,
		in.CloudProvider,
		stores.Run,
		captureService,
		printService,
	)
	a.shareService = shareService

	routes = api.New(ctx, api.Deps{
		Options: apiOptions(cfg),
		Logger:  logger,
		WG:      &a.requests,

		Health:      in.Health,
		Hub:         a.hub,
		RateLimiter: in.RateLimiter,
		Session:     in.Session,

		Camera:       in.Camera,
		CameraHealth: in.CameraHealth,
		Mailer:       in.Mailer,
		MediaHandler: media.SignedHandler(logger, in.Storage),

		AssetService:   service.NewAssetService(stores.Asset, stores.Layout),
		AuthService:    service.NewAuthService(authOptions(cfg.App), in.Session),
		CaptureService: captureService,
		ConfigService: service.NewConfigService(cfg, service.ConfigOptions{
			FilePath: deps.ConfigFilePath,
			Sources:  deps.ConfigSources,
		}),
		FontService: service.NewFontService(service.FontOptions{
			DefaultFamily: defaultFontFamily,
		}, stores.Font, stores.Layout),
		GalleryService:    service.NewGalleryService(stores.Run, stores.Capture, captureService),
		LayoutService:     layoutService,
		OverlayService:    service.NewOverlayService(overlayOptions(cfg.Camera), stores.Overlay),
		PrintService:      printService,
		RunSessionService: service.NewRunSessionService(in.Session),
		ShareService:      shareService,
		SystemService:     service.NewSystemService(systemOptions(cfg.System), in.Health, in.Commands, deps.Stop),
		UpdateService:     service.NewUpdateService(logger, in.Updater, deps.OnUpdated),
	})
	a.handler = routes.Routes()
	// The snapshot of a new client sends the states the checker found last, so it finds them once now
	in.Health.Refresh()

	if !deps.NoServer {
		a.server = server.New(logger, serverOptions(cfg.Server), a.handler)
	}
	return a, nil
}

// Handler returns the HTTP handler of the application.
func (a *App) Handler() http.Handler {
	return a.handler
}

// URL returns the address the server serves the application at, empty without a server.
func (a *App) URL() string {
	if a.server == nil {
		return ""
	}
	return a.server.URL()
}

// Run serves the HTTP server and runs the background work until ctx is canceled or one of them fails.
// It tells systemd that the process is ready once every part runs and the server accepts connections, see sdnotify.
// It returns once all of them and the work the requests started ended, with the first error.
// Close releases what New opened afterward.
func (a *App) Run(ctx context.Context) error {
	g, ctx := errgroup.WithContext(ctx)
	start := func(run func(ctx context.Context) error) {
		g.Go(func() error { return run(ctx) })
	}
	if a.server != nil {
		start(a.server.Run)
	}
	start(a.hub.Run)
	start(func(ctx context.Context) error {
		a.shareService.RunCloudCheck(ctx)
		return nil
	})
	start(func(ctx context.Context) error {
		a.printService.RunMonitor(ctx)
		return nil
	})
	start(func(ctx context.Context) error {
		a.captureService.PrepareOverlay(ctx)
		return nil
	})
	start(a.local.Run)
	start(a.notifier.Run)
	// systemd may start the units that depend on this one once every part runs and the server accepts connections
	if a.server != nil {
		select {
		case <-a.server.Listening():
		case <-ctx.Done():
		}
	}
	if ctx.Err() == nil {
		a.notifier.Ready()
	}

	err := g.Wait()
	a.requests.Wait()
	return err
}

// Close releases what New opened, once Run returned.
func (a *App) Close() error {
	// The capture service runs the captures of requests on goroutines of its own
	if a.captureService != nil {
		a.captureService.Wait()
	}

	return nil
}

// selfShareSigningKey returns the key that signs the self share links, derived from the app secret,
// so the links survive a restart, or a random one for the lifetime of the process.
func selfShareSigningKey(secret string) ([]byte, error) {
	if secret != "" {
		return []byte(secret), nil
	}

	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return nil, fmt.Errorf("generating share signing key: %w", err)
	}
	return key, nil
}

// realtimeSnapshot returns the messages a newly connected client receives:
// the greeting with the version and the settings of the application, and the state of its dependencies.
func realtimeSnapshot(version string, routes *api.API, checker *health.Checker) ([][]byte, error) {
	hello, err := json.Marshal(domain.NewMessage(domain.MessageHello, domain.Hello{
		Version: version,
		Meta:    routes.MetaRevision(),
	}))
	if err != nil {
		return nil, err
	}

	checks, err := json.Marshal(domain.NewMessage(domain.MessageHealth, checker.Reported()))
	if err != nil {
		return nil, err
	}

	return [][]byte{
		hello,
		checks,
	}, nil
}

// broadcast sends a message to every connected client. A failed message is only logged,
// since the clients receive the current state again on their next connect.
func broadcast(logger zerolog.Logger, hub *ws.Hub, message domain.Message) {
	data, err := json.Marshal(message)
	if err != nil {
		logger.Error().Err(err).Str("type", string(message.Type)).Msg("failed to encode message")
		return
	}
	hub.Broadcast(data)
}
