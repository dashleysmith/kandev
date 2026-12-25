import { readProviderWait, type ProviderWait } from "@/lib/provider-wait";
import type { TaskSession } from "@/lib/types/http";
import { isTerminalSessionState } from "@/lib/ws/handlers/session-selection";
import { useSessionComposerRecovery } from "./session-recovery-context";

/** The provider wait to show, or null while another surface owns the session. */
export function useVisibleProviderWait(
  session: TaskSession | null | undefined,
): ProviderWait | null {
  const wait = readProviderWait(session?.metadata);
  const recovery = useSessionComposerRecovery(session?.id);
  // An active recovery card is the one place to act.
  const cardActive = Boolean(recovery?.model || recovery?.bootstrapSetupError);
  return wait !== null && !cardActive && !isTerminalSessionState(session?.state) ? wait : null;
}
