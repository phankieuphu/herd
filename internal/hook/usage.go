package hook

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
)

// Usage summarizes token counts and estimated USD cost parsed from an agent
// transcript (JSONL).
type Usage struct {
	InputTokens  int64
	OutputTokens int64
	CacheCreate  int64
	CacheRead    int64
	CostUSD      float64
	Model        string
	OK           bool
}

// TotalTokens returns all input, cache, and output tokens.
func (u Usage) TotalTokens() int64 {
	return u.InputTokens + u.OutputTokens + u.CacheCreate + u.CacheRead
}

// FormatCost renders a compact USD string like "$0.42" or "$1.25".
// Returns "" if cost is zero or negative.
func (u Usage) FormatCost() string {
	if u.CostUSD <= 0 {
		return ""
	}
	if u.CostUSD < 0.01 {
		return fmt.Sprintf("$%.3f", u.CostUSD)
	}
	return fmt.Sprintf("$%.2f", u.CostUSD)
}

// FormatTokens renders a compact token count like "12.4k" or "1.2M".
func (u Usage) FormatTokens() string {
	n := u.TotalTokens()
	switch {
	case n <= 0:
		return ""
	case n < 1000:
		return fmt.Sprintf("%d", n)
	case n < 1_000_000:
		return fmt.Sprintf("%.1fk", float64(n)/1000)
	default:
		return fmt.Sprintf("%.1fM", float64(n)/1_000_000)
	}
}

type usageLine struct {
	CostUSD float64 `json:"costUSD"`
	Message struct {
		ID    string `json:"id"`
		Model string `json:"model"`
		Usage struct {
			InputTokens              int64 `json:"input_tokens"`
			OutputTokens             int64 `json:"output_tokens"`
			CacheCreationInputTokens int64 `json:"cache_creation_input_tokens"`
			CacheReadInputTokens     int64 `json:"cache_read_input_tokens"`
		} `json:"usage"`
	} `json:"message"`
}

// modelRates returns (input, output, cacheCreate, cacheRead) USD per 1M tokens.
func modelRates(model string) (in, out, cc, cr float64) {
	m := strings.ToLower(model)
	switch {
	case strings.Contains(m, "opus"):
		return 15.0, 75.0, 18.75, 1.50
	case strings.Contains(m, "haiku"):
		return 0.80, 4.0, 1.0, 0.08
	case strings.Contains(m, "sonnet"):
		return 3.0, 15.0, 3.75, 0.30
	case strings.Contains(m, "gpt-5") || strings.Contains(m, "o3") || strings.Contains(m, "codex"):
		return 2.5, 10.0, 2.5, 0.625
	case strings.Contains(m, "gemini"):
		return 1.25, 10.0, 1.25, 0.31
	default:
		// Sensible default (Sonnet-class pricing)
		return 3.0, 15.0, 3.75, 0.30
	}
}

// ParseUsage reads a JSONL transcript and aggregates token usage and USD cost.
// Streaming chunks that share the same message.id are deduplicated by keeping
// the latest (highest) usage entry for that message.
func ParseUsage(r io.Reader) Usage {
	type msgUsage struct {
		in, out, cc, cr int64
		model           string
	}
	byMsg := map[string]msgUsage{}
	var anon []msgUsage
	var explicitCost float64
	var lastModel string

	br := bufio.NewReaderSize(r, 1<<20)
	for {
		line, err := br.ReadBytes('\n')
		if len(line) > 0 {
			var ul usageLine
			if json.Unmarshal(line, &ul) == nil {
				if ul.CostUSD > 0 {
					explicitCost += ul.CostUSD
				}
				if ul.Message.Model != "" {
					lastModel = ul.Message.Model
				}
				u := ul.Message.Usage
				if u.InputTokens > 0 || u.OutputTokens > 0 || u.CacheCreationInputTokens > 0 || u.CacheReadInputTokens > 0 {
					mu := msgUsage{
						in: u.InputTokens, out: u.OutputTokens,
						cc: u.CacheCreationInputTokens, cr: u.CacheReadInputTokens,
						model: ul.Message.Model,
					}
					if ul.Message.ID != "" {
						byMsg[ul.Message.ID] = mu
					} else {
						anon = append(anon, mu)
					}
				}
			}
		}
		if err != nil {
			break
		}
	}

	var res Usage
	res.Model = lastModel
	var estCost float64
	add := func(mu msgUsage) {
		res.InputTokens += mu.in
		res.OutputTokens += mu.out
		res.CacheCreate += mu.cc
		res.CacheRead += mu.cr
		inR, outR, ccR, crR := modelRates(mu.model)
		estCost += (float64(mu.in)*inR + float64(mu.out)*outR + float64(mu.cc)*ccR + float64(mu.cr)*crR) / 1_000_000
	}
	for _, mu := range byMsg {
		add(mu)
	}
	for _, mu := range anon {
		add(mu)
	}
	if explicitCost > 0 {
		res.CostUSD = explicitCost
	} else {
		res.CostUSD = estCost
	}
	res.OK = res.TotalTokens() > 0 || res.CostUSD > 0
	return res
}

// ParseUsageFile parses a transcript file on disk. Errors return an empty Usage.
func ParseUsageFile(path string) Usage {
	f, err := os.Open(path)
	if err != nil {
		return Usage{}
	}
	defer f.Close()
	return ParseUsage(f)
}
