package acp

import (
	"encoding/json"
	"math"
	"strconv"
	"time"

	"github.com/kandev/kandev/internal/agent/runtime/routingerr"
	"github.com/kandev/kandev/internal/agentctl/types/streams"
)

const (
	rejectedRateLimitStatus  = "rejected"
	earliestProviderResetSec = 1577836800 // 2020-01-01T00:00:00Z
	latestProviderResetSec   = 4102444800 // 2100-01-01T00:00:00Z
)

// mergeProviderFailureFields reads explicit optional scalar metadata only.
// ACP Data is adapter-defined: absence means unknown, never permission to parse
// a body/header or reconstruct status/code from prose. Unknown codes are kept
// for diagnostics but do not acquire provider-independent routing semantics.
func mergeProviderFailureFields(projection *streams.ProviderError, data any) {
	fields, ok := data.(map[string]any)
	if !ok {
		return
	}
	if projection.HTTPStatus == 0 {
		projection.HTTPStatus = providerHTTPStatus(fields["statusCode"])
	}
	if projection.ProviderCode == "" {
		code, _ := fields["errorCode"].(string)
		projection.ProviderCode = validProviderErrorMetadataField(code)
	}
}

func providerHTTPStatus(value any) int {
	var status int
	switch value := value.(type) {
	case int:
		status = value
	case float64:
		// JSON numbers decode as float64. Reject fractions and out-of-range
		// values before conversion rather than truncating or overflowing them.
		if value < 400 || value > 599 || value != float64(int(value)) {
			return 0
		}
		status = int(value)
	case json.Number:
		n, err := strconv.Atoi(string(value))
		if err != nil {
			return 0
		}
		status = n
	}
	if status < 400 || status > 599 {
		return 0
	}
	return status
}

// mergeQuotaResetTime keeps a reported reset time only for a failure that
// classifies as an exhausted quota. A short rate limit keeps the retry timing
// that applies without a reset time.
func mergeQuotaResetTime(projection *streams.ProviderError, data any) {
	if projection.ResetAt != nil {
		return
	}
	resetAt, ok := providerResetTime(data)
	if !ok {
		return
	}
	classified := routingerr.Classify(projection.RoutingInput(
		routingerr.PhasePromptSend, projection.ProviderID, projection.Message,
	))
	if classified.Code == routingerr.CodeQuotaLimited {
		projection.ResetAt = &resetAt
	}
}

// providerResetTime reads the reset of the limit that rejected the prompt. A
// rateLimit object with another status describes a quota that is still usable.
func providerResetTime(data any) (time.Time, bool) {
	fields, ok := data.(map[string]any)
	if !ok {
		return time.Time{}, false
	}
	if text, isText := fields["resetsAt"].(string); isText {
		if parsed, err := time.Parse(time.RFC3339, text); err == nil {
			return boundedProviderReset(float64(parsed.Unix()))
		}
	}
	limit, ok := fields["rateLimit"].(map[string]any)
	if !ok || limit["status"] != rejectedRateLimitStatus {
		return time.Time{}, false
	}
	switch seconds := limit["resetsAt"].(type) {
	case float64:
		return boundedProviderReset(seconds)
	case json.Number:
		if parsed, err := seconds.Float64(); err == nil {
			return boundedProviderReset(parsed)
		}
	}
	return time.Time{}, false
}

func boundedProviderReset(seconds float64) (time.Time, bool) {
	if !(seconds >= earliestProviderResetSec && seconds < latestProviderResetSec) {
		return time.Time{}, false
	}
	return time.Unix(int64(math.Ceil(seconds)), 0).UTC(), true
}
