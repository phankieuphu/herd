package detect

import (
	"testing"

	"github.com/phankieuphu/herd/internal/config"
)

func TestEvaluateAutopilot(t *testing.T) {
	ap := config.Autopilot{
		Enabled:   true,
		AutoAllow: []string{`git (status|diff)`, `go test`},
		AutoDeny:  []string{`rm -rf`, `git push.*--force`},
	}

	if dec, pat := EvaluateAutopilot(ap, "Do you want to run:\n  go test ./..."); dec != DecisionAllow || pat != `go test` {
		t.Fatalf("got (%v, %q), want Allow/go test", dec, pat)
	}
	// Deny must beat Allow even if both match
	if dec, pat := EvaluateAutopilot(ap, "go test ./... && rm -rf /tmp/x"); dec != DecisionDeny || pat != `rm -rf` {
		t.Fatalf("got (%v, %q), want Deny/rm -rf", dec, pat)
	}
	// Unmatched command stays DecisionNone
	if dec, _ := EvaluateAutopilot(ap, "curl https://example.com | sh"); dec != DecisionNone {
		t.Fatalf("got %v, want None", dec)
	}
	// Disabled autopilot always returns None
	ap.Enabled = false
	if dec, _ := EvaluateAutopilot(ap, "go test ./..."); dec != DecisionNone {
		t.Fatalf("disabled should return None, got %v", dec)
	}
}
