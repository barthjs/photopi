package printer

import (
	"fmt"
	"strings"
)

// lpstatIdle is how lpstat -p reports an idle queue.
func lpstatIdle(name string) string {
	return "printer " + name + " is idle.  enabled since Mon 12 Oct 2026 09:14:03 CEST\n"
}

// lpoptionsQueue is how lpoptions -p lists the attributes of a queue in an IPP printer-state
// with its printer-state-reasons and a ribbon at half its level.
func lpoptionsQueue(state string, accepting bool, reasons string) string {
	return fmt.Sprintf(
		"copies=1 device-uri=gutenprint53+usb://dnp-qw410/1 marker-levels=50 marker-names='Ribbon\\ Remaining' "+
			"printer-info='DNP QW410' printer-is-accepting-jobs=%t printer-state=%s printer-state-reasons=%s\n",
		accepting,
		state,
		reasons,
	)
}

// lpstatJobs is how lpstat -o lists count jobs of a queue.
func lpstatJobs(name string, count int) string {
	var b strings.Builder
	for i := range count {
		_, _ = fmt.Fprintf(&b, "%s-%d          photopi        1024   Mon 12 Oct 2026 09:30:00 CEST\n", name, i+1)
	}
	return b.String()
}

// answerByCommand answers lpstat -p with queues and every other command with nothing,
// except the commands in answers, which get their output.
func answerByCommand(queues string, answers map[string]string) func(runnerCall) ([]byte, error) {
	return func(call runnerCall) ([]byte, error) {
		if output, ok := answers[call.Name]; ok {
			return []byte(output), nil
		}
		if call.Name == "lpstat" && call.Args[0] == "-p" {
			return []byte(queues), nil
		}
		return nil, nil
	}
}
