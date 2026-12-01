package api_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/barthjs/photopi/internal/api"
)

func TestPrintAccess(t *testing.T) {
	t.Parallel()

	routes := []accessRoute{
		{
			method: http.MethodGet,
			path:   "/api/print/printers",
			arrange: func(h *harness) (string, any) {
				idlePrinter(h)
				return "/api/print/printers", nil
			},
			statuses: map[*clientKind]int{
				clientGuest: http.StatusUnauthorized,
				clientAdmin: http.StatusOK,
			},
		},
		{
			method: http.MethodGet,
			path:   "/api/print/paper-sizes",
			arrange: func(h *harness) (string, any) {
				return "/api/print/paper-sizes?filter[printer]=" + idlePrinter(h), nil
			},
			statuses: map[*clientKind]int{
				clientGuest: http.StatusUnauthorized,
				clientAdmin: http.StatusOK,
			},
		},
		{
			method: http.MethodGet,
			path:   "/api/print/status",
			arrange: func(h *harness) (string, any) {
				return "/api/print/status", nil
			},
			statuses: map[*clientKind]int{
				clientGuest: http.StatusUnauthorized,
				clientAdmin: http.StatusOK,
			},
		},
		{
			method: http.MethodPost,
			path:   "/api/print/test",
			arrange: func(h *harness) (string, any) {
				body := api.PrintTestRequest{
					PrinterName: idlePrinter(h),
				}
				return "/api/print/test", body
			},
			statuses: map[*clientKind]int{
				clientGuest: http.StatusUnauthorized,
				clientAdmin: http.StatusOK,
			},
		},
		{
			method: http.MethodPost,
			path:   "/api/print/resume",
			arrange: func(h *harness) (string, any) {
				body := api.PrintResumeRequest{
					PrinterName: idlePrinter(h),
				}
				return "/api/print/resume", body
			},
			statuses: map[*clientKind]int{
				clientGuest: http.StatusUnauthorized,
				clientAdmin: http.StatusNoContent,
			},
		},
		{
			method: http.MethodPost,
			path:   "/api/print/cancel",
			arrange: func(h *harness) (string, any) {
				body := api.PrintCancelRequest{
					PrinterName: idlePrinter(h),
				}
				return "/api/print/cancel", body
			},
			statuses: map[*clientKind]int{
				clientGuest: http.StatusUnauthorized,
				clientAdmin: http.StatusNoContent,
			},
		},
		{
			method: http.MethodPost,
			path:   "/api/print/media/reset",
			arrange: func(h *harness) (string, any) {
				return "/api/print/media/reset", nil
			},
			statuses: map[*clientKind]int{
				clientGuest: http.StatusUnauthorized,
				clientAdmin: http.StatusNoContent,
			},
		},
	}

	testAccess(t, routes, withPrinting())

	t.Run("runs nothing for a guest", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t)

		for _, route := range routes {
			path, body := route.arrange(h)
			h.Client.Do(route.method, path, body).AssertStatus(route.statuses[clientGuest])
		}

		assert.Zero(t, h.Commands.count())
	})
}

func TestPrinterListHandler(t *testing.T) {
	t.Parallel()

	t.Run("returns the printers", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t)
		idle, disabled := h.Faker.LetterN(8), h.Faker.LetterN(8)
		h.Commands.answer("lpstat", lpstatLine(idle, "idle")+lpstatLine(disabled, "disabled"), nil)

		response := h.asAdmin().GET("/api/print/printers")

		response.AssertOK().AssertJSON([]api.PrinterResponse{
			{
				Name:   idle,
				Status: "idle",
			},
			{
				Name:   disabled,
				Status: "stopped",
			},
		})
		calls := h.Commands.callsOf("lpstat")
		require.Len(t, calls, 1)
		assert.Equal(t, []string{"-p"}, calls[0].Args)
	})

	t.Run("returns no printers without queues", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t)

		response := h.asAdmin().GET("/api/print/printers")

		response.AssertOK().AssertJSONCount("", 0)
	})
}

func TestPaperSizeListHandler(t *testing.T) {
	t.Parallel()

	t.Run("returns the page sizes of the driver", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t)
		printer := idlePrinter(h)
		h.Commands.answer("lpoptions", "PageSize/Media Size: *w288h432 Env10\n", nil)

		response := h.asAdmin().GET("/api/print/paper-sizes?filter[printer]=" + printer)

		response.AssertOK().AssertJSON([]api.PaperSizeResponse{
			{
				Name:     "w288h432",
				WidthMM:  101.6,
				HeightMM: 152.4,
				Default:  true,
			},
			{
				Name: "Env10",
			},
		})
		calls := h.Commands.callsOf("lpoptions")
		require.Len(t, calls, 1)
		assert.Equal(t, []string{"-p", printer, "-l"}, calls[0].Args)
	})

	t.Run("rejects a request without printer", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t)

		response := h.asAdmin().GET("/api/print/paper-sizes")

		response.AssertBadRequest()
	})

	t.Run("returns not found for an unknown queue", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t)
		idlePrinter(h)

		response := h.asAdmin().GET("/api/print/paper-sizes?filter[printer]=" + h.Faker.LetterN(9))

		response.AssertNotFound()
		assert.Empty(t, h.Commands.callsOf("lpoptions"))
	})
}

// idlePrinter lets lpstat report a random, idle printer and returns its name.
func idlePrinter(h *harness) string {
	printer := h.Faker.LetterN(8)
	h.Commands.answer("lpstat", lpstatLine(printer, "idle"), nil)
	return printer
}

func TestPrintStatusGetHandler(t *testing.T) {
	t.Parallel()

	t.Run("returns the state of the queue and the media roll", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t, withPrinting())
		h.Commands.answer("lpoptions", lpoptionsQueue("5", "media-empty-error"), nil)

		response := h.asAdmin().GET("/api/print/status")

		response.AssertOK().AssertJSON(api.PrintStatusResponse{
			PrinterName: h.Config.Print.PrinterName,
			Status:      "stopped",
			Accepting:   true,
			Reasons:     []string{"media-empty-error"},
			Markers: []api.PrinterMarkerResponse{
				{
					Name:  "Ribbon Remaining",
					Level: new(50),
				},
			},
			MediaCapacity: h.Config.Print.MediaCapacity,
			MediaLeft:     h.Config.Print.MediaCapacity,
		})
	})

	t.Run("reports a queue CUPS does not know as unavailable", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t, withPrinting())
		h.Commands.answer("lpoptions", "", nil)

		response := h.asAdmin().GET("/api/print/status")

		response.AssertOK().AssertJSONPath("status", "unavailable").AssertJSONPath("accepting", false)
	})

	t.Run("returns not found while printing is off", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t)

		response := h.asAdmin().GET("/api/print/status")

		response.AssertNotFound()
	})
}

func TestPrintTestHandler(t *testing.T) {
	t.Parallel()

	t.Run("reports whether the printer is ready", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name    string
			options string
			err     error
			ok      bool
		}{
			{
				name:    "idle",
				options: lpoptionsQueue("3", "none"),
				ok:      true,
			},
			{
				name:    "printing",
				options: lpoptionsQueue("4", "none"),
				ok:      true,
			},
			{
				name:    "stopped",
				options: lpoptionsQueue("5", "none"),
			},
			{
				name:    "holding new jobs",
				options: lpoptionsQueue("3", "hold-new-jobs"),
			},
			{
				name: "not known to CUPS",
			},
			{
				name: "unreachable",
				err:  errFake,
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				h := newHarness(t)
				printer := h.Faker.LetterN(8)
				h.Commands.answer("lpoptions", tt.options, tt.err)

				result := h.asAdmin().POST("/api/print/test", api.PrintTestRequest{
					PrinterName: printer,
				}).AssertOK().Decode[api.ConfigTestResponse]()

				assert.Equal(t, tt.ok, result.OK)
				calls := h.Commands.callsOf("lpoptions")
				require.Len(t, calls, 1)
				assert.Equal(t, []string{"-p", printer}, calls[0].Args)
				assert.Empty(t, h.Commands.callsOf("lp"), "testing a printer must not print")
			})
		}
	})

	t.Run("rejects invalid input", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t)

		response := h.asAdmin().POST("/api/print/test", api.PrintTestRequest{})

		assertFieldError(t, response, "printerName", "required")
	})
}

func TestPrintResumeHandler(t *testing.T) {
	t.Parallel()

	testPrintQueueAction(t, printQueueAction{
		path: "/api/print/resume",
		request: func(printer string) any {
			return api.PrintResumeRequest{
				PrinterName: printer,
			}
		},
		command: "cupsenable",
		args: func(printer string) []string {
			return []string{"--release", printer}
		},
	})
}

func TestPrintCancelHandler(t *testing.T) {
	t.Parallel()

	testPrintQueueAction(t, printQueueAction{
		path: "/api/print/cancel",
		request: func(printer string) any {
			return api.PrintCancelRequest{
				PrinterName: printer,
			}
		},
		command: "cancel",
		args: func(printer string) []string {
			return []string{"-a", printer}
		},
	})
}

// printQueueAction is an endpoint that runs one CUPS command on a printer queue.
type printQueueAction struct {
	path    string
	request func(printer string) any
	command string
	args    func(printer string) []string
}

// testPrintQueueAction runs the subtests every endpoint shares that runs a CUPS command on a printer queue.
func testPrintQueueAction(t *testing.T, action printQueueAction) {
	t.Helper()

	t.Run("runs the CUPS command for a known queue", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t)
		printer := h.Faker.LetterN(8)
		h.Commands.answer("lpstat", lpstatLine(printer, "disabled"), nil)

		response := h.asAdmin().POST(action.path, action.request(printer))

		response.AssertNoContent()
		calls := h.Commands.callsOf(action.command)
		require.Len(t, calls, 1)
		assert.Equal(t, action.args(printer), calls[0].Args)
	})

	t.Run("rejects invalid input", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t)

		response := h.asAdmin().POST(action.path, action.request(""))

		assertFieldError(t, response, "printerName", "required")
	})

	t.Run("returns not found for an unknown queue", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t)
		h.Commands.answer("lpstat", lpstatLine(h.Faker.LetterN(8), "idle"), nil)

		response := h.asAdmin().POST(action.path, action.request(h.Faker.LetterN(9)))

		response.AssertNotFound()
		assert.Empty(t, h.Commands.callsOf(action.command))
	})

	t.Run("reports a failing command", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t)
		printer := h.Faker.LetterN(8)
		h.Commands.answer("lpstat", lpstatLine(printer, "idle"), nil)
		h.Commands.answer(action.command, h.Faker.LoremIpsumSentence(4), errFake)

		response := h.asAdmin().POST(action.path, action.request(printer))

		response.AssertStatus(http.StatusInternalServerError)
	})
}

func TestPrintMediaResetHandler(t *testing.T) {
	t.Parallel()

	t.Run("starts the count of a new roll", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t, withPrinting())
		run := h.completeRun()
		h.Client.POST(sharePath(run)+"/print", nil).AssertStatus(http.StatusAccepted)
		h.awaitJob(sharePath(run) + "/print")
		h.asAdmin().GET("/api/print/status").AssertJSONPath("mediaPrinted", float64(1))

		response := h.asAdmin().POST("/api/print/media/reset", nil)

		response.AssertNoContent()
		h.asAdmin().GET("/api/print/status").AssertJSONPath("mediaPrinted", float64(0))
	})
}
