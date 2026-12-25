package controller

import (
	"context"
	"testing"
)

func TestQuotaResumeOptionThroughProfileLifecycle(t *testing.T) {
	ctx := context.Background()
	ctrl, _ := newClaudeProfileController("claude-acp")
	created, err := ctrl.CreateProfile(ctx, CreateProfileRequest{AgentID: "agent-1", Name: "Default", Model: "model-1"})
	if err != nil {
		t.Fatalf("CreateProfile: %v", err)
	}
	if created.ResumeAfterQuotaReset {
		t.Fatal("a new profile resumes after a quota reset without opting in")
	}

	enabled := true
	updated, err := ctrl.UpdateProfile(ctx, UpdateProfileRequest{ID: created.ID, ResumeAfterQuotaReset: &enabled})
	if err != nil {
		t.Fatalf("UpdateProfile: %v", err)
	}
	if !updated.ResumeAfterQuotaReset {
		t.Fatal("the option was not saved")
	}

	name := "Renamed"
	renamed, err := ctrl.UpdateProfile(ctx, UpdateProfileRequest{ID: created.ID, Name: &name})
	if err != nil {
		t.Fatalf("rename profile: %v", err)
	}
	if !renamed.ResumeAfterQuotaReset {
		t.Fatal("an unrelated edit cleared the option")
	}

	duplicate, err := ctrl.DuplicateProfile(ctx, DuplicateProfileRequest{ID: created.ID})
	if err != nil {
		t.Fatalf("DuplicateProfile: %v", err)
	}
	if !duplicate.ResumeAfterQuotaReset {
		t.Fatal("the copy lost the option")
	}
}
