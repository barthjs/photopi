package printer

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/barthjs/photopi/internal/apitest"
)

func TestCUPSPrinter_ListQueues(t *testing.T) {
	t.Parallel()

	queue := apitest.Faker(t).LetterN(8)

	tests := []struct {
		name    string
		output  string
		err     error
		want    []Queue
		wantErr bool
	}{
		{
			name:   "returns the queues",
			output: lpstatIdle(queue),
			want: []Queue{
				{
					Name:   queue,
					Status: QueueIdle,
				},
			},
		},
		{
			name: "returns no queues when lpstat exits non-zero without queues",
			err: &exec.ExitError{
				Stderr: []byte("lpstat: No destinations added.\n"),
			},
			want: nil,
		},
		{
			name: "fails when the scheduler is not running",
			err: &exec.ExitError{
				Stderr: []byte("lpstat: Scheduler is not running.\n"),
			},
			wantErr: true,
		},
		{
			name:    "fails without lpstat",
			err:     errors.New("executable file not found"),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			runner := &fakeRunner{
				respond: func(runnerCall) ([]byte, error) { return []byte(tt.output), tt.err },
			}

			queues, err := newCUPSPrinter(runner).ListQueues(t.Context())

			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, queues)
			call := runner.Calls()[0]
			assert.Equal(t, []string{"-p"}, call.Args)
			assert.Equal(t, cupsEnv, call.Env, "lpstat answers in English")
		})
	}
}

func TestParseQueues(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		output string
		want   []Queue
	}{
		{
			name: "returns every queue state lpstat reports",
			output: "printer DNP_DS_RX1 is idle.  enabled since Mon 12 Oct 2026 09:14:03 CEST\n" +
				"printer Office now printing Office-12.  enabled since Mon 12 Oct 2026 09:15:44 CEST\n" +
				"printer Canon disabled since Mon 12 Oct 2026 09:20:11 CEST -\n" +
				"\tPaused\n" +
				"printer Selphy is holding new jobs.  enabled since Mon 12 Oct 2026 09:21:00 CEST\n",
			want: []Queue{
				{
					Name:   "DNP_DS_RX1",
					Status: QueueIdle,
				},
				{
					Name:   "Office",
					Status: QueuePrinting,
				},
				{
					Name:   "Canon",
					Status: QueueStopped,
				},
				{
					Name:   "Selphy",
					Status: QueueHolding,
				},
			},
		},
		{
			name:   "returns the instance of a queue",
			output: "printer DNP_DS_RX1/glossy is idle.  enabled since Mon 12 Oct 2026 09:14:03 CEST\n",
			want: []Queue{
				{
					Name:   "DNP_DS_RX1/glossy",
					Status: QueueIdle,
				},
			},
		},
		{
			name:   "returns no queues for empty output",
			output: "",
			want:   nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			queues := parseQueues([]byte(tt.output))

			assert.Equal(t, tt.want, queues)
		})
	}
}

func TestCUPSPrinter_GetQueue(t *testing.T) {
	t.Parallel()

	queue := apitest.Faker(t).LetterN(8)

	t.Run("returns the state of the queue of a destination", func(t *testing.T) {
		t.Parallel()

		runner := &fakeRunner{
			respond: func(runnerCall) ([]byte, error) { return []byte(lpoptionsQueue("3", true, "none")), nil },
		}

		state, err := newCUPSPrinter(runner).GetQueue(t.Context(), queue+"/glossy")

		require.NoError(t, err)
		assert.Equal(t, QueueIdle, state.Status)
		assert.Equal(t, []string{"-p", queue}, runner.Calls()[0].Args)
	})

	t.Run("returns not found for a queue lpoptions does not know", func(t *testing.T) {
		t.Parallel()

		runner := &fakeRunner{}

		_, err := newCUPSPrinter(runner).GetQueue(t.Context(), queue)

		assert.ErrorIs(t, err, ErrQueueNotFound)
	})

	t.Run("reports a failing lpoptions", func(t *testing.T) {
		t.Parallel()

		runner := &fakeRunner{
			respond: func(runnerCall) ([]byte, error) { return nil, errors.New("exit status 1") },
		}

		_, err := newCUPSPrinter(runner).GetQueue(t.Context(), queue)

		assert.ErrorContains(t, err, "lpoptions")
	})
}

func TestParseQueueState(t *testing.T) {
	t.Parallel()

	ribbon := []Marker{
		{
			Name:  "Ribbon Remaining",
			Level: 50,
		},
	}

	tests := []struct {
		name    string
		options string
		want    QueueState
	}{
		{
			name:    "reads an idle queue with its supplies",
			options: lpoptionsQueue("3", true, "none"),
			want: QueueState{
				Status:    QueueIdle,
				Accepting: true,
				Reasons:   []string{},
				Markers:   ribbon,
			},
		},
		{
			name:    "reads a printing queue",
			options: lpoptionsQueue("4", true, "none"),
			want: QueueState{
				Status:    QueuePrinting,
				Accepting: true,
				Reasons:   []string{},
				Markers:   ribbon,
			},
		},
		{
			name:    "reads a stopped queue with its reasons",
			options: lpoptionsQueue("5", true, "media-empty-error,cover-open-report"),
			want: QueueState{
				Status:    QueueStopped,
				Accepting: true,
				Reasons:   []string{"media-empty-error", "cover-open-report"},
				Markers:   ribbon,
			},
		},
		{
			name:    "reads a queue that holds new jobs",
			options: lpoptionsQueue("3", false, "hold-new-jobs"),
			want: QueueState{
				Status:  QueueHolding,
				Reasons: []string{"hold-new-jobs"},
				Markers: ribbon,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, parseQueueState(parseOptions([]byte(tt.options))))
		})
	}
}

func TestParseOptions(t *testing.T) {
	t.Parallel()

	t.Run("removes the quotes and escapes of the values", func(t *testing.T) {
		t.Parallel()

		options := parseOptions([]byte(`copies=1 marker-names='Black\ TK-1140,Waste\ Toner' printer-info="DNP \"QW\" 410" printer-location` + "\n"))

		assert.Equal(t, map[string]string{
			"copies":           "1",
			"marker-names":     "Black TK-1140,Waste Toner",
			"printer-info":     `DNP "QW" 410`,
			"printer-location": "",
		}, options)
	})
}

func TestParseMarkers(t *testing.T) {
	t.Parallel()

	t.Run("marks a missing or unknown level as unknown", func(t *testing.T) {
		t.Parallel()

		markers := parseMarkers("Ribbon,Paper,Waste", "-3,120")

		assert.Equal(t, []Marker{
			{
				Name:  "Ribbon",
				Level: -1,
			},
			{
				Name:  "Paper",
				Level: 100,
			},
			{
				Name:  "Waste",
				Level: -1,
			},
		}, markers)
	})
}

func TestCUPSPrinter_ListPaperSizes(t *testing.T) {
	t.Parallel()

	queue := apitest.Faker(t).LetterN(8)

	t.Run("returns the page sizes of the driver", func(t *testing.T) {
		t.Parallel()

		runner := &fakeRunner{
			respond: answerByCommand(lpstatIdle(queue), map[string]string{
				"lpoptions": "PageSize/Media Size: *w288h432 w288h288 w288h432-div2\nResolution/Resolution: *300dpi\n",
			}),
		}

		sizes, err := newCUPSPrinter(runner).ListPaperSizes(t.Context(), queue)

		require.NoError(t, err)
		assert.Equal(t, []PaperSize{
			{
				Name:     "w288h432",
				WidthMM:  101.6,
				HeightMM: 152.4,
				Default:  true,
			},
			{
				Name:     "w288h288",
				WidthMM:  101.6,
				HeightMM: 101.6,
			},
			{
				Name:     "w288h432-div2",
				WidthMM:  101.6,
				HeightMM: 152.4,
			},
		}, sizes)
		assert.Equal(t, []string{"-p", queue, "-l"}, runner.Calls()[1].Args)
	})

	t.Run("returns not found for an unknown queue", func(t *testing.T) {
		t.Parallel()

		runner := &fakeRunner{
			respond: answerByCommand(lpstatIdle(queue), nil),
		}

		_, err := newCUPSPrinter(runner).ListPaperSizes(t.Context(), queue+"x")

		assert.ErrorIs(t, err, ErrQueueNotFound)
		assert.Len(t, runner.Calls(), 1, "lpoptions never sees an unknown queue")
	})
}

func TestParsePaperSizes(t *testing.T) {
	t.Parallel()

	t.Run("leaves out the placeholder for custom sizes", func(t *testing.T) {
		t.Parallel()

		sizes := parsePaperSizes([]byte("PageSize/Media Size: *A4 Letter Custom.WIDTHxHEIGHT\n"))

		assert.Equal(t, []PaperSize{
			{
				Name:     "A4",
				WidthMM:  210,
				HeightMM: 297,
				Default:  true,
			},
			{
				Name:     "Letter",
				WidthMM:  215.9,
				HeightMM: 279.4,
			},
		}, sizes)
	})

	t.Run("returns none without a PageSize option", func(t *testing.T) {
		t.Parallel()

		sizes := parsePaperSizes([]byte("lpoptions: Unable to get PPD file for DNP: No such file or directory\n"))

		assert.Empty(t, sizes)
	})
}

func TestPaperDimensions(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		paper      string
		wantWidth  float64
		wantHeight float64
	}{
		{
			name:       "reads a size named in points",
			paper:      "w324h576",
			wantWidth:  114.3,
			wantHeight: 203.2,
		},
		{
			name:       "reads a PWG name in inches",
			paper:      "na_index-4x6_4x6in",
			wantWidth:  101.6,
			wantHeight: 152.4,
		},
		{
			name:       "reads a PWG name in millimeters",
			paper:      "iso_a5_148x210mm",
			wantWidth:  148,
			wantHeight: 210,
		},
		{
			name:       "knows a common PPD name",
			paper:      "A6",
			wantWidth:  105,
			wantHeight: 148,
		},
		{
			name:  "returns zeros for a name without its size",
			paper: "Env10",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			width, height := paperDimensions(tt.paper)

			assert.Equal(t, tt.wantWidth, width)
			assert.Equal(t, tt.wantHeight, height)
		})
	}
}

func TestCUPSPrinter_ListJobs(t *testing.T) {
	t.Parallel()

	queue := apitest.Faker(t).LetterN(8)

	t.Run("returns the jobs of the queue of a destination", func(t *testing.T) {
		t.Parallel()

		runner := &fakeRunner{
			respond: func(runnerCall) ([]byte, error) { return []byte(lpstatJobs(queue, 2)), nil },
		}

		jobs, err := newCUPSPrinter(runner).ListJobs(t.Context(), queue+"/glossy")

		require.NoError(t, err)
		assert.Equal(t, []string{queue + "-1", queue + "-2"}, jobs)
		assert.Equal(t, []string{"-o", queue}, runner.Calls()[0].Args)
	})

	t.Run("reports a failing lpstat", func(t *testing.T) {
		t.Parallel()

		runner := &fakeRunner{
			respond: func(runnerCall) ([]byte, error) { return nil, errors.New("exit status 1") },
		}

		_, err := newCUPSPrinter(runner).ListJobs(t.Context(), queue)

		assert.ErrorContains(t, err, "lpstat -o")
	})
}

func TestParseJobs(t *testing.T) {
	t.Parallel()

	t.Run("leaves out the jobs of a queue whose name starts alike", func(t *testing.T) {
		t.Parallel()

		jobs := parseJobs([]byte(lpstatJobs("DNP", 1)+lpstatJobs("DNP_other", 1)), "DNP")

		assert.Equal(t, []string{"DNP-1"}, jobs)
	})
}

func TestCUPSPrinter_Submit(t *testing.T) {
	t.Parallel()

	queue := apitest.Faker(t).LetterN(8)
	document := []byte("%PDF-1.4\n")

	t.Run("hands the document to lp with the paper size and filling the paper", func(t *testing.T) {
		t.Parallel()

		runner := &fakeRunner{
			respond: func(runnerCall) ([]byte, error) {
				return []byte("request id is " + queue + "-42 (1 file(s))\n"), nil
			},
		}

		jobID, err := newCUPSPrinter(runner).Submit(t.Context(), queue, document, SubmitOptions{
			PaperSize: "w288h432",
			Fill:      true,
		})

		require.NoError(t, err)
		assert.Equal(t, queue+"-42", jobID)
		call := runner.Calls()[0]
		assert.Equal(t, "lp", call.Name)
		assert.Equal(t, []string{"-d", queue, "-o", "PageSize=w288h432", "-o", "print-scaling=fill"}, call.Args[:6])
		assert.Equal(t, document, call.File)
		_, statErr := os.Stat(call.Args[len(call.Args)-1])
		assert.True(t, os.IsNotExist(statErr), "the temporary file is removed")
	})

	t.Run("leaves the paper and the scaling to the queue without options", func(t *testing.T) {
		t.Parallel()

		runner := &fakeRunner{}

		jobID, err := newCUPSPrinter(runner).Submit(t.Context(), queue, document, SubmitOptions{})

		require.NoError(t, err)
		assert.Empty(t, jobID, "lp named no job")
		assert.Equal(t, []string{"-d", queue}, runner.Calls()[0].Args[:2])
		assert.Len(t, runner.Calls()[0].Args, 3)
	})

	t.Run("reports the output of a failing lp", func(t *testing.T) {
		t.Parallel()

		runner := &fakeRunner{
			respond: func(runnerCall) ([]byte, error) {
				return []byte("lp: Destination \"" + queue + "\" is not accepting jobs.\n"), errors.New("exit status 1")
			},
		}

		_, err := newCUPSPrinter(runner).Submit(t.Context(), queue, document, SubmitOptions{})

		assert.ErrorContains(t, err, "is not accepting jobs")
	})
}

func TestWriteTempFile(t *testing.T) {
	t.Parallel()

	t.Run("stores the content", func(t *testing.T) {
		t.Parallel()

		data := []byte(apitest.Faker(t).LoremIpsumSentence(5))

		path, err := writeTempFile("printer-test-*.txt", data)

		require.NoError(t, err)
		t.Cleanup(func() { _ = os.Remove(path) })
		stored, err := os.ReadFile(path)
		require.NoError(t, err)
		assert.True(t, bytes.Equal(data, stored))
	})
}

func TestParseJobID(t *testing.T) {
	t.Parallel()

	t.Run("returns the job ID", func(t *testing.T) {
		t.Parallel()

		jobID := parseJobID([]byte("request id is DNP-7 (1 file(s))\n"))

		assert.Equal(t, "DNP-7", jobID)
	})

	t.Run("returns nothing for empty output", func(t *testing.T) {
		t.Parallel()

		jobID := parseJobID(nil)

		assert.Empty(t, jobID)
	})
}

func TestCUPSPrinter_Resume(t *testing.T) {
	t.Parallel()

	queue := apitest.Faker(t).LetterN(8)

	t.Run("lets the queue accept jobs and enables it with its held jobs", func(t *testing.T) {
		t.Parallel()

		runner := &fakeRunner{
			respond: answerByCommand(lpstatIdle(queue), nil),
		}

		err := newCUPSPrinter(runner).Resume(t.Context(), queue+"/glossy")

		require.NoError(t, err)
		calls := runner.Calls()
		require.Len(t, calls, 3)
		assert.Equal(t, runnerCall{
			Name: "cupsaccept",
			Args: []string{queue},
			Env:  cupsEnv,
		}, calls[1])
		assert.Equal(t, runnerCall{
			Name: "cupsenable",
			Args: []string{"--release", queue},
			Env:  cupsEnv,
		}, calls[2])
	})

	testQueueCommand(t, "cupsaccept", (*cupsPrinter).Resume)
}

func TestCUPSPrinter_Cancel(t *testing.T) {
	t.Parallel()

	queue := apitest.Faker(t).LetterN(8)

	t.Run("cancels every job of the queue", func(t *testing.T) {
		t.Parallel()

		runner := &fakeRunner{
			respond: answerByCommand(lpstatIdle(queue), nil),
		}

		err := newCUPSPrinter(runner).Cancel(t.Context(), queue)

		require.NoError(t, err)
		calls := runner.Calls()
		require.Len(t, calls, 2)
		assert.Equal(t, "cancel", calls[1].Name)
		assert.Equal(t, []string{"-a", queue}, calls[1].Args)
	})

	testQueueCommand(t, "cancel", (*cupsPrinter).Cancel)
}

// testQueueCommand runs the subtests every method shares that runs a CUPS command on a known queue.
func testQueueCommand(t *testing.T, command string, run func(*cupsPrinter, context.Context, string) error) {
	t.Helper()

	queue := apitest.Faker(t).LetterN(8)

	t.Run("returns not found for an unknown queue", func(t *testing.T) {
		t.Parallel()

		runner := &fakeRunner{
			respond: answerByCommand(lpstatIdle(queue), nil),
		}

		err := run(newCUPSPrinter(runner), t.Context(), "-a")

		assert.ErrorIs(t, err, ErrQueueNotFound)
		assert.Len(t, runner.Calls(), 1, "only lpstat runs")
	})

	t.Run("reports a failing command", func(t *testing.T) {
		t.Parallel()

		runner := &fakeRunner{
			respond: func(call runnerCall) ([]byte, error) {
				if call.Name == command {
					return []byte("Forbidden"), errors.New("exit status 1")
				}
				return []byte(lpstatIdle(queue)), nil
			},
		}

		err := run(newCUPSPrinter(runner), t.Context(), queue)

		assert.ErrorContains(t, err, "Forbidden")
	})
}

func TestExecRunner_Output(t *testing.T) {
	t.Parallel()

	t.Run("runs the program with the added environment", func(t *testing.T) {
		t.Parallel()

		out, err := execRunner{}.Output(t.Context(), cupsEnv, "printenv", "LC_ALL")

		require.NoError(t, err)
		assert.Equal(t, "C\n", string(out))
	})
}

func TestExecRunner_CombinedOutput(t *testing.T) {
	t.Parallel()

	t.Run("returns the output of a failing program", func(t *testing.T) {
		t.Parallel()

		out, err := execRunner{}.CombinedOutput(t.Context(), nil, "sh", "-c", "echo failed >&2; exit 1")

		require.Error(t, err)
		assert.Equal(t, "failed\n", string(out))
	})
}
