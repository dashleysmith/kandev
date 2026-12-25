package handlers

import (
	"context"
	"errors"
	"fmt"

	"github.com/kandev/kandev/internal/agentctl/types/streams"
	"github.com/kandev/kandev/internal/orchestrator"
	"github.com/kandev/kandev/internal/orchestrator/messagequeue"
	"github.com/kandev/kandev/internal/task/models"
)

// deliveryModeSteer asks for the message to reach a running turn without
// ending it. Any sender that may queue a message may ask for it.
const deliveryModeSteer = orchestrator.ExternalFollowUpDeliverySteer

// errSteerNotDelivered means that the agent never got the message, so the
// sender may send it again.
var errSteerNotDelivered = errors.New("the message could not be delivered to the running turn")

// runningTurnSteerer is implemented by the orchestrator. A launcher without it
// queues the message instead.
type runningTurnSteerer interface {
	QueueAndSteerForPeerMessage(
		ctx context.Context, identity messagequeue.QueueSessionIdentity, prompt string, metadata map[string]interface{},
	) (*orchestrator.SteeredMessage, error)
}

var _ runningTurnSteerer = (*orchestrator.Service)(nil)

func validateMessageDeliveryMode(mode string) error {
	switch mode {
	case "", deliveryModeQueued, deliveryModeInterrupt, deliveryModeSteer:
		return nil
	default:
		return fmt.Errorf("delivery_mode must be %q, %q or %q", deliveryModeQueued, deliveryModeSteer, deliveryModeInterrupt)
	}
}

// deliverTaskMessage dispatches the message in the requested delivery mode. A
// target without a running turn takes the message as an ordinary prompt.
func (h *Handlers) deliverTaskMessage(
	ctx context.Context,
	taskID string,
	session *models.TaskSession,
	prompt string,
	metadata map[string]interface{},
	mode string,
	pinnedTarget bool,
) (taskMessageDispatchResult, error) {
	steerer, canSteer := h.sessionLauncher.(runningTurnSteerer)
	if mode == deliveryModeSteer && canSteer && session.State == models.TaskSessionStateRunning {
		return h.steerTaskMessage(ctx, steerer, taskID, session, prompt, metadata)
	}
	return h.dispatchTaskMessage(ctx, taskID, session, prompt, metadata, mode == deliveryModeInterrupt, pinnedTarget)
}

func (h *Handlers) steerTaskMessage(
	ctx context.Context,
	steerer runningTurnSteerer,
	taskID string,
	session *models.TaskSession,
	prompt string,
	metadata map[string]interface{},
) (taskMessageDispatchResult, error) {
	identity, err := h.resolveTaskMessageQueueIdentity(ctx, taskID, session)
	if err != nil {
		return taskMessageDispatchResult{}, err
	}
	steered, err := steerer.QueueAndSteerForPeerMessage(ctx, identity, prompt, metadata)
	if errors.Is(err, messagequeue.ErrQueueFull) {
		return taskMessageDispatchResult{}, h.queueFullError(ctx, identity)
	}
	if err != nil {
		return taskMessageDispatchResult{}, fmt.Errorf("failed to queue message: %w", err)
	}
	result := taskMessageDispatchResult{
		status: taskMessageStatusQueued, sessionID: session.ID,
		queuedEntryID: steered.Entry.ID, messageID: steered.MessageID,
	}
	switch steered.Status {
	case "":
		return result, nil
	case models.MessageSteerStatusUncertain:
		result.status = ""
		return result, fmt.Errorf("%w; do not send it again", streams.ErrSteerUncertain)
	case models.MessageSteerStatusNotDelivered:
		result.status = ""
		return result, errSteerNotDelivered
	default:
		result.status = taskMessageStatusSent
		return result, nil
	}
}

// queueFullError describes the full queue of one session to the sender.
func (h *Handlers) queueFullError(ctx context.Context, identity messagequeue.QueueSessionIdentity) error {
	status, err := h.sessionLauncher.GetMessageQueue().Snapshot(ctx, identity)
	if err != nil {
		return fmt.Errorf("read full queue status: %w", err)
	}
	return &queueFullDispatchError{
		sessionID: identity.SessionID, queueSize: status.Count, max: status.Max, entries: status.Entries,
	}
}
