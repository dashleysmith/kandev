package models

import (
	"encoding/json"
	"time"
)

// QuotaResumeState is the durable phase of one wait for a provider quota reset.
type QuotaResumeState string

const (
	QuotaResumeWaiting QuotaResumeState = "waiting"
	// QuotaResumeSending marks the provider call as started. Its outcome is
	// unknown after a restart, so it is never sent again.
	QuotaResumeSending QuotaResumeState = "sending"
	// QuotaResumeResumed marks the running turn as one that Kandev resumed.
	QuotaResumeResumed QuotaResumeState = "resumed"
	QuotaResumeStopped QuotaResumeState = "stopped"
)

// QuotaResumeReason says why Kandev stopped waiting without resuming.
type QuotaResumeReason string

const (
	QuotaResumeReasonNoNewResetTime  QuotaResumeReason = "no_new_reset_time"
	QuotaResumeReasonNotResumed      QuotaResumeReason = "not_resumed"
	QuotaResumeReasonDeliveryUnknown QuotaResumeReason = "delivery_unknown"
)

// QuotaResumeRecord holds the times and identities of one wait. It never
// contains the interrupted prompt or a provider payload.
type QuotaResumeRecord struct {
	ID                   string            `json:"id"`
	State                QuotaResumeState  `json:"state"`
	ResetAt              time.Time         `json:"reset_at"`
	ResumeAt             time.Time         `json:"resume_at"`
	WorkflowStepID       string            `json:"workflow_step_id"`
	NativeConversationID string            `json:"native_conversation_id"`
	Attempts             int               `json:"attempts"`
	Reason               QuotaResumeReason `json:"reason,omitempty"`
}

// LoadQuotaResumeRecord decodes the session metadata record and rejects
// unknown states and incomplete identities.
func LoadQuotaResumeRecord(metadata map[string]interface{}) (*QuotaResumeRecord, bool) {
	raw, ok := metadata[SessionMetaKeyQuotaResume]
	if !ok || raw == nil {
		return nil, false
	}
	encoded, err := json.Marshal(raw)
	if err != nil {
		return nil, false
	}
	var record QuotaResumeRecord
	if err := json.Unmarshal(encoded, &record); err != nil {
		return nil, false
	}
	if record.ID == "" || record.NativeConversationID == "" || record.Attempts < 0 ||
		record.ResetAt.IsZero() || record.ResumeAt.Before(record.ResetAt) {
		return nil, false
	}
	switch record.State {
	case QuotaResumeWaiting, QuotaResumeSending, QuotaResumeResumed, QuotaResumeStopped:
		return &record, true
	default:
		return nil, false
	}
}
