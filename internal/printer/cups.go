package printer

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// cupsEnv makes the CUPS commands answer in English, which the parsers of their output expect.
var cupsEnv = []string{"LC_ALL=C"}

const (
	mmPerInch = 25.4
	ptPerInch = 72
)

// cupsPrinter prints through the CUPS commands lpstat, lpoptions, lp, cupsaccept, cupsenable, and cancel.
type cupsPrinter struct {
	runner Runner
}

// newCUPSPrinter creates a cupsPrinter that runs the commands through runner.
func newCUPSPrinter(runner Runner) *cupsPrinter {
	return &cupsPrinter{
		runner: runner,
	}
}

// ListQueues implements Printer. It returns every queue known to lpstat.
func (p *cupsPrinter) ListQueues(ctx context.Context) ([]Queue, error) {
	out, err := p.runner.Output(ctx, cupsEnv, "lpstat", "-p")
	if err == nil {
		return parseQueues(out), nil
	}

	exitErr, ok := errors.AsType[*exec.ExitError](err)
	if !ok {
		return nil, fmt.Errorf("printer: running lpstat -p: %w", err)
	}

	message := strings.TrimSpace(string(exitErr.Stderr) + "\n" + string(out))
	if strings.Contains(message, "No destinations added") {
		return nil, nil
	}
	return nil, fmt.Errorf("printer: running lpstat -p: %w (%s)", err, message)
}

// lpstatLinePattern matches the status line of one queue in the output of lpstat -p.
var lpstatLinePattern = regexp.MustCompile(`^printer\s+(\S+)\s+(is idle|now printing|disabled since|is holding new jobs)\b`)

// lpstatStatuses maps the wording of lpstat -p onto the queue status.
var lpstatStatuses = map[string]QueueStatus{
	"is idle":             QueueIdle,
	"now printing":        QueuePrinting,
	"disabled since":      QueueStopped,
	"is holding new jobs": QueueHolding,
}

// parseQueues parses the status line of every queue in the output of lpstat -p and ignores other lines.
func parseQueues(output []byte) []Queue {
	var queues []Queue
	for line := range strings.SplitSeq(string(output), "\n") {
		match := lpstatLinePattern.FindStringSubmatch(line)
		if match == nil {
			continue
		}
		queues = append(queues, Queue{
			Name:   match[1],
			Status: lpstatStatuses[match[2]],
		})
	}

	return queues
}

// GetQueue implements Printer. It reads the state of a queue from lpoptions -p,
// which lists the attributes of the queue as options.
func (p *cupsPrinter) GetQueue(ctx context.Context, name string) (QueueState, error) {
	out, err := p.runner.Output(ctx, cupsEnv, "lpoptions", "-p", queueName(name))
	if err != nil {
		return QueueState{}, fmt.Errorf("printer: running lpoptions for queue %q: %w", name, err)
	}

	// lpoptions answers a queue it does not know with nothing
	options := parseOptions(out)
	if _, found := options["printer-state"]; !found {
		return QueueState{}, ErrQueueNotFound
	}
	return parseQueueState(options), nil
}

// ipp printer-state values, see RFC 8011.
const (
	ippPrinterProcessing = "4"
	ippPrinterStopped    = "5"
)

// parseQueueState maps the attributes of a queue onto its state.
func parseQueueState(options map[string]string) QueueState {
	reasons := slices.DeleteFunc(splitList(options["printer-state-reasons"]), func(reason string) bool { return reason == "none" })
	state := QueueState{
		Status:    QueueIdle,
		Accepting: options["printer-is-accepting-jobs"] == "true",
		Reasons:   reasons,
		Markers:   parseMarkers(options["marker-names"], options["marker-levels"]),
	}

	switch {
	case options["printer-state"] == ippPrinterStopped:
		state.Status = QueueStopped
	case slices.Contains(reasons, "hold-new-jobs"):
		state.Status = QueueHolding
	case options["printer-state"] == ippPrinterProcessing:
		state.Status = QueuePrinting
	}

	return state
}

// parseOptions splits the output of lpoptions -p into its options. Values are quoted or escape a character
// with a backslash like the arguments of a shell, so the quotes and backslashes are removed.
func parseOptions(output []byte) map[string]string {
	options := make(map[string]string)
	var token strings.Builder
	flush := func() {
		if token.Len() == 0 {
			return
		}
		key, value, _ := strings.Cut(token.String(), "=")
		options[key] = value
		token.Reset()
	}

	var quote rune
	escaped := false
	for _, r := range string(output) {
		switch {
		case escaped:
			_, _ = token.WriteRune(r)
			escaped = false
		case r == '\\':
			escaped = true
		case quote != 0 && r == quote:
			quote = 0
		case quote != 0:
			_, _ = token.WriteRune(r)
		case r == '\'' || r == '"':
			quote = r
		case unicode.IsSpace(r):
			flush()
		default:
			_, _ = token.WriteRune(r)
		}
	}
	flush()

	return options
}

// parseMarkers pairs the names of the supplies of a printer with their levels.
// A missing level or one of the negative IPP values for an unknown level becomes -1.
func parseMarkers(names, levels string) []Marker {
	nameList := splitList(names)
	levelList := splitList(levels)

	markers := make([]Marker, 0, len(nameList))
	for i, name := range nameList {
		level := -1
		if i < len(levelList) {
			if parsed, err := strconv.Atoi(levelList[i]); err == nil && parsed >= 0 {
				level = min(parsed, 100)
			}
		}
		markers = append(markers, Marker{
			Name:  name,
			Level: level,
		})
	}

	return markers
}

// splitList splits the comma-separated values of a multi-valued attribute, empty for an empty value.
func splitList(value string) []string {
	if value == "" {
		return nil
	}
	return strings.Split(value, ",")
}

// ListPaperSizes implements Printer. It reads the page sizes of a known queue from lpoptions -l.
func (p *cupsPrinter) ListPaperSizes(ctx context.Context, name string) ([]PaperSize, error) {
	queue, err := p.knownQueue(ctx, name)
	if err != nil {
		return nil, err
	}

	out, err := p.runner.Output(ctx, cupsEnv, "lpoptions", "-p", queue, "-l")
	if err != nil {
		return nil, fmt.Errorf("printer: running lpoptions -l for queue %q: %w", queue, err)
	}

	return parsePaperSizes(out), nil
}

// parsePaperSizes reads the PageSize option from the output of lpoptions -l, which lists one option per line
// as "PageSize/Media Size: *A4 A5 Custom.WIDTHxHEIGHT" with the default marked by an asterisk.
// The placeholder for custom sizes is left out, since only sizes the driver names are printed on.
func parsePaperSizes(output []byte) []PaperSize {
	var sizes []PaperSize
	for line := range strings.SplitSeq(string(output), "\n") {
		key, values, found := strings.Cut(line, ":")
		if !found || !strings.HasPrefix(key, "PageSize/") {
			continue
		}

		for value := range strings.FieldsSeq(values) {
			name, isDefault := strings.CutPrefix(value, "*")
			if strings.HasPrefix(name, "Custom.") {
				continue
			}

			widthMM, heightMM := paperDimensions(name)
			sizes = append(sizes, PaperSize{
				Name:     name,
				WidthMM:  widthMM,
				HeightMM: heightMM,
				Default:  isDefault,
			})
		}
	}

	return sizes
}

// pointSizePattern matches a size named by its width and height in points, such as w288h432,
// which Gutenprint and other PPD drivers use, with an optional suffix like -div2 for a cut.
var pointSizePattern = regexp.MustCompile(`^w(\d+(?:\.\d+)?)h(\d+(?:\.\d+)?)(?:[-_.].*)?$`)

// pwgSizePattern matches the dimensions at the end of a self-describing PWG media name,
// such as na_index-4x6_4x6in or iso_a4_210x297mm.
var pwgSizePattern = regexp.MustCompile(`_(\d+(?:\.\d+)?)x(\d+(?:\.\d+)?)(mm|in)$`)

// namedPaperSizes are the common PPD page sizes whose names do not carry their dimensions, in millimeters.
var namedPaperSizes = map[string][2]float64{
	"A3":       {297, 420},
	"A4":       {210, 297},
	"A5":       {148, 210},
	"A6":       {105, 148},
	"Letter":   {215.9, 279.4},
	"Legal":    {215.9, 355.6},
	"Postcard": {100, 148},
}

// paperDimensions returns the width and height of a page size in millimeters, rounded to a tenth,
// or zeros if its name does not reveal them.
func paperDimensions(name string) (widthMM, heightMM float64) {
	if match := pointSizePattern.FindStringSubmatch(name); match != nil {
		return parseDimension(match[1], mmPerInch/ptPerInch), parseDimension(match[2], mmPerInch/ptPerInch)
	}

	if match := pwgSizePattern.FindStringSubmatch(name); match != nil {
		factor := 1.0
		if match[3] == "in" {
			factor = mmPerInch
		}
		return parseDimension(match[1], factor), parseDimension(match[2], factor)
	}

	if size, ok := namedPaperSizes[name]; ok {
		return size[0], size[1]
	}

	return 0, 0
}

// parseDimension converts a decimal length to millimeters by factor, rounded to a tenth.
// The patterns only let numbers through, so a parse error cannot happen and yields 0.
func parseDimension(value string, factor float64) float64 {
	number, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0
	}
	return math.Round(number*factor*10) / 10
}

// ListJobs implements Printer. It returns the IDs of the jobs a queue holds, as lpstat -o lists them.
func (p *cupsPrinter) ListJobs(ctx context.Context, name string) ([]string, error) {
	queue := queueName(name)
	out, err := p.runner.Output(ctx, cupsEnv, "lpstat", "-o", queue)
	if err != nil {
		return nil, fmt.Errorf("printer: running lpstat -o %s: %w", queue, err)
	}

	return parseJobs(out, queue), nil
}

// parseJobs returns the job IDs of a queue in the output of lpstat -o,
// which lists one job per line, starting with its ID "<queue>-<number>".
func parseJobs(output []byte, queue string) []string {
	var jobs []string
	for line := range strings.SplitSeq(string(output), "\n") {
		if !strings.HasPrefix(line, queue+"-") {
			continue
		}
		jobID, _, _ := strings.Cut(line, " ")
		jobs = append(jobs, jobID)
	}
	return jobs
}

// Submit implements Printer. It hands the document to lp in a temporary file, which it removes after the call.
func (p *cupsPrinter) Submit(ctx context.Context, name string, document []byte, options SubmitOptions) (string, error) {
	path, err := writeTempFile("printer-*.pdf", document)
	if err != nil {
		return "", err
	}
	defer func() { _ = os.Remove(path) }()

	args := []string{"-d", name}
	if options.PaperSize != "" {
		args = append(args, "-o", "PageSize="+options.PaperSize)
	}
	if options.Fill {
		args = append(args, "-o", "print-scaling=fill")
	}
	args = append(args, path)

	out, err := p.runner.CombinedOutput(ctx, cupsEnv, "lp", args...)
	if err != nil {
		return "", fmt.Errorf("printer: running lp for queue %q: %w (%s)", name, err, strings.TrimSpace(string(out)))
	}

	return parseJobID(out), nil
}

// writeTempFile writes data to a new temp file matching pattern and returns its path.
// It leaves no file behind on failure.
func writeTempFile(pattern string, data []byte) (string, error) {
	tmp, err := os.CreateTemp("", pattern)
	if err != nil {
		return "", fmt.Errorf("printer: creating temp file: %w", err)
	}
	tmpPath := tmp.Name()

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
		return "", fmt.Errorf("printer: writing temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return "", fmt.Errorf("printer: closing temp file: %w", err)
	}

	return tmpPath, nil
}

// lpRequestPattern matches the job ID in the answer of lp, "request id is <queue>-<number> (1 file(s))".
var lpRequestPattern = regexp.MustCompile(`request id is (\S+)`)

// parseJobID returns the job ID that lp reports, or an empty string if its answer holds none.
func parseJobID(output []byte) string {
	match := lpRequestPattern.FindSubmatch(output)
	if match == nil {
		return ""
	}
	return string(match[1])
}

// Resume implements Printer. It runs cupsaccept and then cupsenable with the release of the held jobs on a known queue,
// since a queue can reject new jobs, be stopped, and hold its jobs at the same time.
func (p *cupsPrinter) Resume(ctx context.Context, name string) error {
	queue, err := p.knownQueue(ctx, name)
	if err != nil {
		return err
	}

	if err := p.runQueueCommand(ctx, queue, "cupsaccept"); err != nil {
		return err
	}
	return p.runQueueCommand(ctx, queue, "cupsenable", "--release")
}

// Cancel implements Printer. It runs cancel for every job of a known queue.
func (p *cupsPrinter) Cancel(ctx context.Context, name string) error {
	queue, err := p.knownQueue(ctx, name)
	if err != nil {
		return err
	}

	return p.runQueueCommand(ctx, queue, "cancel", "-a")
}

// runQueueCommand runs a CUPS command with its flags on a queue.
func (p *cupsPrinter) runQueueCommand(ctx context.Context, queue, command string, flags ...string) error {
	out, err := p.runner.CombinedOutput(ctx, cupsEnv, command, append(flags, queue)...)
	if err != nil {
		return fmt.Errorf("printer: running %s for queue %q: %w (%s)", command, queue, err, strings.TrimSpace(string(out)))
	}
	return nil
}

// knownQueue returns the queue of name, or ErrQueueNotFound if lpstat does not know it.
func (p *cupsPrinter) knownQueue(ctx context.Context, name string) (string, error) {
	queues, err := p.ListQueues(ctx)
	if err != nil {
		return "", err
	}

	queue := queueName(name)
	if !slices.ContainsFunc(queues, func(q Queue) bool { return q.Name == queue }) {
		return "", ErrQueueNotFound
	}
	return queue, nil
}

// queueName returns the queue of a destination, without the instance after a slash,
// since only the job of a destination uses the instance.
func queueName(name string) string {
	queue, _, _ := strings.Cut(name, "/")
	return queue
}

// execRunner runs the programs on the host through os/exec.
type execRunner struct{}

// Output implements Runner.
func (execRunner) Output(ctx context.Context, env []string, name string, args ...string) ([]byte, error) {
	return command(ctx, env, name, args).Output()
}

// CombinedOutput implements Runner.
func (execRunner) CombinedOutput(ctx context.Context, env []string, name string, args ...string) ([]byte, error) {
	return command(ctx, env, name, args).CombinedOutput()
}

// command builds the command for a program with env added to the environment of the process.
func command(ctx context.Context, env []string, name string, args []string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Env = append(os.Environ(), env...)
	return cmd
}
