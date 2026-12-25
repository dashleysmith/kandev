package main

import (
	"testing"
	"time"
)

func TestUsageLimitError(t *testing.T) {
	now := time.Date(2026, 12, 24, 17, 0, 0, 0, time.UTC)
	limit := usageLimitError("/usage-limit:90", now)
	if limit == nil {
		t.Fatal("scenario command was not recognized")
	}
	data, _ := limit.Data.(map[string]any)
	if data["resetsAt"] != "2026-12-24T17:01:30Z" {
		t.Fatalf("reset time = %v, want 90 seconds after the prompt", data["resetsAt"])
	}
	for _, prompt := range []string{"/usage-limit", "/usage-limit:soon", "explain /usage-limit:90"} {
		if usageLimitError(prompt, now) != nil {
			t.Fatalf("prompt %q must not reach the scenario", prompt)
		}
	}
}
