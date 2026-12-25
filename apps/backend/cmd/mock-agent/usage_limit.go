package main

import (
	"regexp"
	"strconv"
	"strings"
	"time"

	acp "github.com/coder/acp-go-sdk"
)

// usageLimitCmdRe matches `/usage-limit:<seconds>`, a prompt that ends at a
// usage limit which resets that many seconds later.
var usageLimitCmdRe = regexp.MustCompile(`(?i)^/(?:e2e:)?usage-limit:(\d{1,6})$`)

// usageLimitError returns the error response of a usage limit scenario, or nil
// for any other prompt. The runtime stays usable, as with a real provider.
func usageLimitError(prompt string, now time.Time) *acp.RequestError {
	match := usageLimitCmdRe.FindStringSubmatch(stripKandevSystem(strings.TrimSpace(prompt)))
	if match == nil {
		return nil
	}
	seconds, err := strconv.Atoi(match[1])
	if err != nil {
		return nil
	}
	resetsAt := now.Add(time.Duration(seconds) * time.Second).UTC()
	return &acp.RequestError{
		Code:    -32603,
		Message: "You've hit your usage limit",
		Data:    map[string]any{"resetsAt": resetsAt.Format(time.RFC3339)},
	}
}
