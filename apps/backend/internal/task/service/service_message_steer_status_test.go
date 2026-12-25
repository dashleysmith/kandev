package service

import (
	"context"
	"testing"

	"github.com/kandev/kandev/internal/task/models"
	"github.com/stretchr/testify/require"
)

// The request and the agent's evidence travel separately, so every order of
// arrival must leave the message with the most specific status.
func TestSetUserMessageSteerStatusKeepsTheMostSpecificOutcome(t *testing.T) {
	const (
		sent         = models.MessageSteerStatusSent
		inTurn       = models.MessageSteerStatusInTurn
		afterTurn    = models.MessageSteerStatusAfterTurn
		notDelivered = models.MessageSteerStatusNotDelivered
		uncertain    = models.MessageSteerStatusUncertain
	)
	for name, tc := range map[string]struct {
		writes []models.MessageSteerStatus
		want   models.MessageSteerStatus
	}{
		"evidence after the request":              {[]models.MessageSteerStatus{sent, inTurn}, inTurn},
		"evidence before the request returns":     {[]models.MessageSteerStatus{inTurn, sent}, inTurn},
		"lost answer":                             {[]models.MessageSteerStatus{sent, uncertain}, uncertain},
		"lost answer after evidence":              {[]models.MessageSteerStatus{afterTurn, uncertain}, afterTurn},
		"late evidence settles an uncertain send": {[]models.MessageSteerStatus{uncertain, inTurn}, inTurn},
		"refused by the agent":                    {[]models.MessageSteerStatus{sent, notDelivered}, notDelivered},
		"outcome is final":                        {[]models.MessageSteerStatus{afterTurn, inTurn}, afterTurn},
	} {
		t.Run(name, func(t *testing.T) {
			svc, _, repo := newMessageTestService(t)
			ctx := context.Background()
			message := seedMessage(t, repo, &models.Message{
				ID: "steered", Content: "also check the tests", AuthorType: models.MessageAuthorUser,
				Metadata: map[string]interface{}{"plan_mode": true},
			})
			for _, status := range tc.writes {
				found, err := svc.SetUserMessageSteerStatus(ctx, message.ID, "sess-msg", status)
				require.NoError(t, err)
				require.True(t, found)
			}
			stored, err := svc.GetMessage(ctx, message.ID)
			require.NoError(t, err)
			require.Equal(t, string(tc.want), stored.Metadata[models.MessageMetaKeySteerStatus])
			require.Equal(t, true, stored.Metadata["plan_mode"])
			require.NotContains(t, stored.Metadata, models.MessageMetaKeyDeliveryStatus)
		})
	}
}

func TestSetUserMessageSteerStatusRejectsAnotherSession(t *testing.T) {
	svc, _, repo := newMessageTestService(t)
	ctx := context.Background()
	message := seedMessage(t, repo, &models.Message{ID: "steered", Content: "text", AuthorType: models.MessageAuthorUser})

	found, err := svc.SetUserMessageSteerStatus(ctx, message.ID, "another-session", models.MessageSteerStatusInTurn)
	require.NoError(t, err)
	require.False(t, found)
	stored, err := svc.GetMessage(ctx, message.ID)
	require.NoError(t, err)
	require.NotContains(t, stored.Metadata, models.MessageMetaKeySteerStatus)
}
