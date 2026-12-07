package detect

import (
	"regexp"
	"strings"

	"github.com/phankieuphu/herd/internal/config"
)

// Decision is the outcome of evaluating autopilot guardrails on a prompt screen.
type Decision int

const (
	DecisionNone Decision = iota
	DecisionAllow
	DecisionDeny
)

// EvaluateAutopilot inspects the tail of a pane's visible screen against
// configured autopilot rules. AutoDeny always takes precedence over AutoAllow.
// Returns the decision and the matching pattern (if any).
func EvaluateAutopilot(ap config.Autopilot, screen string) (Decision, string) {
	if !ap.Enabled || strings.TrimSpace(screen) == "" {
		return DecisionNone, ""
	}
	tail := tailLines(screen, 25)
	for _, pat := range ap.AutoDeny {
		re, err := regexp.Compile(pat)
		if err != nil {
			continue
		}
		if re.MatchString(tail) {
			return DecisionDeny, pat
		}
	}
	for _, pat := range ap.AutoAllow {
		re, err := regexp.Compile(pat)
		if err != nil {
			continue
		}
		if re.MatchString(tail) {
			return DecisionAllow, pat
		}
	}
	return DecisionNone, ""
}

func tailLines(s string, n int) string {
	lines := strings.Split(s, "\n")
	var nonEmpty []string
	for _, l := range lines {
		if strings.TrimSpace(l) != "" {
			nonEmpty = append(nonEmpty, l)
		}
	}
	if len(nonEmpty) > n {
		nonEmpty = nonEmpty[len(nonEmpty)-n:]
	}
	return strings.Join(nonEmpty, "\n")
}
