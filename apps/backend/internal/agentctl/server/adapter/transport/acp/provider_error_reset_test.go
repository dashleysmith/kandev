package acp

import (
	"encoding/json"
	"testing"
	"time"

	acpsdk "github.com/coder/acp-go-sdk"
)

func TestProviderErrorResetTime(t *testing.T) {
	const quota = "You've hit your weekly limit"
	reset := time.Date(2026, 12, 28, 9, 0, 0, 0, time.UTC)
	seconds := float64(reset.Unix())
	cases := []struct {
		name    string
		message string
		data    any
		want    *time.Time
	}{
		{name: "reported time", message: quota, data: map[string]any{"resetsAt": "2026-12-28T09:00:00.000Z"}, want: &reset},
		{name: "reported time with offset", message: quota, data: map[string]any{"resetsAt": "2026-12-28T10:00:00+01:00"}, want: &reset},
		{name: "rejected limit", message: quota, data: map[string]any{"rateLimit": map[string]any{"status": "rejected", "resetsAt": seconds}}, want: &reset},
		{name: "rejected limit as number text", message: quota, data: map[string]any{"rateLimit": map[string]any{"status": "rejected", "resetsAt": json.Number("1798448400")}}, want: &reset},
		{name: "malformed time falls back to the limit", message: quota, data: map[string]any{"resetsAt": "soon", "rateLimit": map[string]any{"status": "rejected", "resetsAt": seconds}}, want: &reset},
		{name: "limit still usable", message: quota, data: map[string]any{"rateLimit": map[string]any{"status": "allowed_warning", "resetsAt": seconds}}},
		{name: "limit without status", message: quota, data: map[string]any{"rateLimit": map[string]any{"resetsAt": seconds}}},
		{name: "milliseconds", message: quota, data: map[string]any{"rateLimit": map[string]any{"status": "rejected", "resetsAt": seconds * 1000}}},
		{name: "year out of range", message: quota, data: map[string]any{"resetsAt": "9999-12-31T00:00:00Z"}},
		{name: "wrong types", message: quota, data: map[string]any{"resetsAt": seconds, "rateLimit": "rejected"}},
		{name: "not an object", message: quota, data: "2026-12-28T09:00:00Z"},
		{name: "short rate limit", message: "API Error: 429 Too Many Requests", data: map[string]any{"statusCode": float64(429), "resetsAt": "2026-12-28T09:00:00Z"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			projection := ProviderErrorFromError(
				&acpsdk.RequestError{Code: -32003, Message: tc.message, Data: tc.data}, claudeAgentID, "model-a",
			)
			if projection == nil {
				t.Fatal("provider error was not projected")
			}
			if (projection.ResetAt == nil) != (tc.want == nil) ||
				(tc.want != nil && !projection.ResetAt.Equal(*tc.want)) {
				t.Fatalf("reset = %v, want %v", projection.ResetAt, tc.want)
			}
		})
	}
}
