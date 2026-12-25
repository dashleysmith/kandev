package store

import (
	"context"
	"testing"

	"github.com/kandev/kandev/internal/agent/settings/models"
)

func TestQuotaResumeOptionRoundTrip(t *testing.T) {
	repo := newFreshRepo(t)
	ctx := context.Background()
	if err := repo.CreateAgent(ctx, &models.Agent{ID: "a1", Name: "test-agent"}); err != nil {
		t.Fatalf("create agent: %v", err)
	}
	profile := &models.AgentProfile{ID: "p1", AgentID: "a1", Name: "Default", AgentDisplayName: "Test", Model: "model-1"}
	if err := repo.CreateAgentProfile(ctx, profile); err != nil {
		t.Fatalf("create profile: %v", err)
	}
	assertQuotaResumeOption(t, repo, "p1", false)

	for _, enabled := range []bool{true, false} {
		profile.ResumeAfterQuotaReset = enabled
		if err := repo.UpdateAgentProfile(ctx, profile); err != nil {
			t.Fatalf("update profile: %v", err)
		}
		assertQuotaResumeOption(t, repo, "p1", enabled)
	}

	enabled := &models.AgentProfile{ID: "p2", AgentID: "a1", Name: "Resume", AgentDisplayName: "Test", Model: "model-1", ResumeAfterQuotaReset: true}
	if err := repo.CreateAgentProfile(ctx, enabled); err != nil {
		t.Fatalf("create enabled profile: %v", err)
	}
	assertQuotaResumeOption(t, repo, "p2", true)
}

func TestQuotaResumeOptionLegacyProfilesStayOff(t *testing.T) {
	db := newLegacyDB(t)
	if _, err := db.Exec(`INSERT INTO agents (id, name, created_at, updated_at) VALUES ('a1', 'test-agent', datetime('now'), datetime('now'))`); err != nil {
		t.Fatalf("seed agent: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO agent_profiles (id, agent_id, name, agent_display_name, model, created_at, updated_at)
		VALUES ('p1', 'a1', 'Default', 'Test', 'model-1', datetime('now'), datetime('now'))`); err != nil {
		t.Fatalf("seed profile: %v", err)
	}
	for range 2 {
		repo, err := newSQLiteRepository(db, db, nil, false)
		if err != nil {
			t.Fatalf("newSQLiteRepository: %v", err)
		}
		assertQuotaResumeOption(t, repo, "p1", false)
	}
}

func TestQuotaResumeOptionSurvivesTableRebuild(t *testing.T) {
	db := newLegacyDB(t)
	if _, err := db.Exec(`ALTER TABLE agent_profiles ADD COLUMN resume_after_quota_reset INTEGER NOT NULL DEFAULT 0`); err != nil {
		t.Fatalf("add option to legacy schema: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO agents (id, name, created_at, updated_at) VALUES ('a1', 'test-agent', datetime('now'), datetime('now'))`); err != nil {
		t.Fatalf("seed agent: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO agent_profiles (id, agent_id, name, agent_display_name, model, resume_after_quota_reset, created_at, updated_at)
		VALUES ('p1', 'a1', 'Resume', 'Test', 'model-1', 1, datetime('now'), datetime('now'))`); err != nil {
		t.Fatalf("seed profile: %v", err)
	}
	repo, err := newSQLiteRepository(db, db, nil, false)
	if err != nil {
		t.Fatalf("newSQLiteRepository: %v", err)
	}
	assertQuotaResumeOption(t, repo, "p1", true)
}

func assertQuotaResumeOption(t *testing.T, repo *sqliteRepository, profileID string, want bool) {
	t.Helper()
	profile, err := repo.GetAgentProfile(context.Background(), profileID)
	if err != nil {
		t.Fatalf("get profile %s: %v", profileID, err)
	}
	if profile.ResumeAfterQuotaReset != want {
		t.Fatalf("profile %s resume_after_quota_reset = %v, want %v", profileID, profile.ResumeAfterQuotaReset, want)
	}
}
