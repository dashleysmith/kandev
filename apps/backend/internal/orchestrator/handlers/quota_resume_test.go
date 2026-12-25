package handlers

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	ws "github.com/kandev/kandev/pkg/websocket"
)

func TestCancelQuotaResumeRequiresSessionAndWait(t *testing.T) {
	handlers := setupOrchestratorHandlers(t)
	for _, payload := range []map[string]string{
		{"session_id": "s1"},
		{"quota_resume_id": "wait-1"},
	} {
		response, err := handlers.wsCancelQuotaResume(context.Background(),
			createTestMessage(t, ws.ActionSessionQuotaResumeCancel, payload))
		require.NoError(t, err)
		require.Equal(t, ws.ErrorCodeValidation, parseError(t, response).Code)
	}
}
