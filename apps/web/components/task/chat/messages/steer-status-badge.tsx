import { useTranslation } from "react-i18next";

/** What Kandev knows about a message that was sent into a running turn. */
const STEER_STATUSES = ["sent", "in_turn", "after_turn", "not_delivered", "uncertain"] as const;

export type SteerStatus = (typeof STEER_STATUSES)[number];

const LABEL_KEYS = {
  sent: "task:steerStatusSent",
  in_turn: "task:steerStatusInTurn",
  after_turn: "task:steerStatusAfterTurn",
  not_delivered: "task:deliveryMessageNotDelivered",
  uncertain: "task:steerStatusUncertain",
} as const satisfies Record<SteerStatus, string>;

const NEUTRAL = "bg-muted/50 text-muted-foreground";
const WARNING = "bg-amber-500/15 text-amber-700 dark:text-amber-300";

export function steerStatusFromMetadata(value: unknown): SteerStatus | null {
  return STEER_STATUSES.find((status) => status === value) ?? null;
}

export function SteerStatusBadge({ status }: { status: SteerStatus }) {
  const { t } = useTranslation();
  const needsAttention = status === "not_delivered" || status === "uncertain";
  return (
    <span
      role="status"
      data-testid="user-message-steer-status"
      data-status={status}
      className={`inline-flex items-center rounded-full px-2 py-0.5 text-[10px] ${needsAttention ? WARNING : NEUTRAL}`}
    >
      {t(LABEL_KEYS[status])}
    </span>
  );
}
