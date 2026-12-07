package hook

import (
	"math"
	"strings"
	"testing"
)

func TestParseUsageDeduplicatesStreamingMessages(t *testing.T) {
	jsonl := strings.Join([]string{
		`{"type":"assistant","message":{"id":"msg_1","model":"claude-sonnet-4-5","usage":{"input_tokens":1000,"output_tokens":100}}}`,
		`{"type":"assistant","message":{"id":"msg_1","model":"claude-sonnet-4-5","usage":{"input_tokens":1000,"output_tokens":500,"cache_read_input_tokens":10000}}}`,
		`{"type":"assistant","message":{"id":"msg_2","model":"claude-sonnet-4-5","usage":{"input_tokens":2000,"output_tokens":1000,"cache_creation_input_tokens":5000}}}`,
	}, "\n")

	u := ParseUsage(strings.NewReader(jsonl))
	if !u.OK {
		t.Fatal("expected OK")
	}
	if u.InputTokens != 3000 || u.OutputTokens != 1500 || u.CacheRead != 10000 || u.CacheCreate != 5000 {
		t.Fatalf("unexpected tokens: %+v", u)
	}
	// Expected Sonnet cost:
	// (3000*3 + 1500*15 + 5000*3.75 + 10000*0.30) / 1e6 = (9000 + 22500 + 18750 + 3000)/1e6 = 0.05325
	if math.Abs(u.CostUSD-0.05325) > 1e-6 {
		t.Fatalf("cost = %f, want 0.05325", u.CostUSD)
	}
	if got := u.FormatCost(); got != "$0.05" {
		t.Fatalf("FormatCost = %q, want $0.05", got)
	}
	if got := u.FormatTokens(); got != "19.5k" {
		t.Fatalf("FormatTokens = %q, want 19.5k", got)
	}
}

func TestParseUsageExplicitCostWins(t *testing.T) {
	jsonl := `{"costUSD":0.42,"message":{"id":"m1","model":"claude-opus-4","usage":{"input_tokens":100,"output_tokens":50}}}`
	u := ParseUsage(strings.NewReader(jsonl))
	if !u.OK || math.Abs(u.CostUSD-0.42) > 1e-6 {
		t.Fatalf("unexpected usage: %+v", u)
	}
	if u.FormatCost() != "$0.42" {
		t.Fatalf("FormatCost = %q", u.FormatCost())
	}
}

func TestParseUsageEmpty(t *testing.T) {
	u := ParseUsage(strings.NewReader("not json\n{}"))
	if u.OK || u.FormatCost() != "" || u.FormatTokens() != "" {
		t.Fatalf("expected empty usage, got %+v", u)
	}
}
