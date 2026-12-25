"use client";

import { useState } from "react";
import { IconAlertTriangle, IconClock } from "@tabler/icons-react";
import { controlSizingClassName } from "@kandev/ui/control-sizing";
import { useTranslation } from "react-i18next";
import { useToast } from "@/components/toast-provider";
import { cancelQuotaResume } from "@/lib/api/domains/session-api";
import { formatDateTime, formatTime } from "@/lib/i18n/formats";
import type { TaskSession } from "@/lib/types/http";
import { ComposerWarning, ComposerWarningRow } from "./composer-warning";
import { useVisibleProviderWait } from "./use-visible-provider-wait";

const STOP_REASON_KEYS: Record<string, string> = {
  no_new_reset_time: "task:quotaResumeNoNewResetTime",
  not_resumed: "task:quotaResumeNotResumed",
  delivery_unknown: "task:quotaResumeDeliveryUnknown",
};

type QuotaResume =
  | { id: string; state: "waiting"; resumeAt: Date }
  | { id: string; state: "stopped"; reasonKey: string };

function readQuotaResume(metadata: TaskSession["metadata"]): QuotaResume | null {
  const record = metadata?.quota_resume;
  if (typeof record !== "object" || record === null) return null;
  const { id, state, resume_at, reason } = record as Record<string, unknown>;
  if (typeof id !== "string" || id === "") return null;
  if (state === "waiting" && typeof resume_at === "string") {
    const resumeAt = new Date(resume_at);
    return Number.isNaN(resumeAt.getTime()) ? null : { id, state, resumeAt };
  }
  const reasonKey = typeof reason === "string" ? STOP_REASON_KEYS[reason] : undefined;
  return state === "stopped" && reasonKey ? { id, state, reasonKey } : null;
}

function formatResumeTime(resumeAt: Date): string {
  const today = resumeAt.toDateString() === new Date().toDateString();
  return today ? formatTime(resumeAt) : formatDateTime(resumeAt);
}

type QuotaResumeNoticeProps = { session?: TaskSession | null };

/**
 * Shows an automatic resume that waits for a quota reset, or why it stopped. A
 * visible provider wait shows it instead, so that a session has one notice.
 */
export function QuotaResumeNotice({ session }: QuotaResumeNoticeProps) {
  const quotaResume = readQuotaResume(session?.metadata);
  const providerWait = useVisibleProviderWait(session);
  if (!session || !quotaResume || providerWait) return null;
  const waiting = quotaResume.state === "waiting";
  return (
    <ComposerWarning role="status" data-testid="quota-resume-notice" data-state={quotaResume.state}>
      <ComposerWarningRow icon={waiting ? IconClock : IconAlertTriangle}>
        <QuotaResumeContent
          key={quotaResume.id}
          sessionId={session.id}
          quotaResume={quotaResume}
          waitingKey="task:quotaResumeWaiting"
        />
      </ComposerWarningRow>
    </ComposerWarning>
  );
}

/** The automatic resume as a line of the provider wait notice. */
export function ProviderWaitQuotaResume({ session }: QuotaResumeNoticeProps) {
  const quotaResume = readQuotaResume(session?.metadata);
  if (!session || !quotaResume) return null;
  return (
    <div
      className="flex min-w-0 items-center gap-2"
      data-testid="provider-wait-quota-resume"
      data-state={quotaResume.state}
    >
      <QuotaResumeContent
        key={quotaResume.id}
        sessionId={session.id}
        quotaResume={quotaResume}
        waitingKey="task:quotaResumeAt"
      />
    </div>
  );
}

function QuotaResumeContent({
  sessionId,
  quotaResume,
  waitingKey,
}: {
  sessionId: string;
  quotaResume: QuotaResume;
  waitingKey: string;
}) {
  const { t } = useTranslation();
  const { toast } = useToast();
  const [ending, setEnding] = useState(false);
  const waiting = quotaResume.state === "waiting";
  const end = async () => {
    setEnding(true);
    try {
      await cancelQuotaResume(sessionId, quotaResume.id);
    } catch {
      toast({ title: t("task:quotaResumeCancelFailed"), variant: "error" });
    } finally {
      setEnding(false);
    }
  };
  return (
    <>
      <span className="min-w-0 flex-1 text-xs break-words">
        {quotaResume.state === "waiting"
          ? t(waitingKey, { time: formatResumeTime(quotaResume.resumeAt) })
          : t(quotaResume.reasonKey)}
      </span>
      <button
        type="button"
        aria-label={waiting ? t("task:quotaResumeCancel") : undefined}
        data-testid="quota-resume-end"
        disabled={ending}
        onClick={() => void end()}
        className={controlSizingClassName(
          "standard",
          "inline-flex shrink-0 cursor-pointer items-center rounded px-2 text-xs font-medium hover:bg-muted focus-visible:ring-2 focus-visible:ring-ring disabled:cursor-default disabled:opacity-50",
        )}
      >
        {waiting ? t("common:cancel") : t("task:dismiss")}
      </button>
    </>
  );
}
