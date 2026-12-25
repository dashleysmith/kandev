import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { TaskSession } from "@/lib/types/http";
import { ProviderWaitNotice } from "./provider-wait-notice";
import { QuotaResumeNotice } from "./quota-resume-notice";

// The hook returns its context for every composer with a provider, with or
// without an active recovery card.
const IDLE_RECOVERY = { model: null, bootstrapSetupError: null };
const recovery = vi.hoisted(() => ({ current: null as object | null }));
const activity = vi.hoisted(() => vi.fn());
const request = vi.hoisted(() => vi.fn());

vi.mock("./session-recovery-context", () => ({
  useSessionComposerRecovery: () => recovery.current,
}));
vi.mock("@/components/toast-provider", () => ({ useToast: () => ({ toast: vi.fn() }) }));
vi.mock("./composer-disclosure", () => ({ useComposerActivity: activity }));
const connection = vi.hoisted(() => ({ status: "connected" }));
vi.mock("@/lib/ws/connection", () => ({
  getWebSocketClient: () => ({ request, getStatus: () => connection.status }),
}));

const FUTURE = "2999-01-01T00:00:00Z";

function session(wait: Record<string, unknown> | null): TaskSession {
  return {
    id: "session-1",
    state: "WAITING_FOR_INPUT",
    metadata: {
      fixed_profile_resource_wait: wait && { incarnation_id: "one", scope: "credential", ...wait },
    },
  } as unknown as TaskSession;
}

function notice() {
  return screen.queryByTestId("provider-wait-notice");
}

afterEach(() => {
  cleanup();
  recovery.current = IDLE_RECOVERY;
  activity.mockClear();
  request.mockReset();
});

describe("ProviderWaitNotice", () => {
  beforeEach(() => {
    recovery.current = IDLE_RECOVERY;
  });

  it.each([
    ["quota_limited", FUTURE, "Claude usage limit reached", "Resets at"],
    ["rate_limited", FUTURE, "Claude rate limit reached", "Resets at"],
    ["provider_overloaded", FUTURE, "Claude is unavailable", "Resets at"],
    ["quota_limited", "2000-01-01T00:00:00Z", "Claude usage limit reached", "Checking whether"],
    ["account_blocked", undefined, "Claude account needs attention", "account hold is released"],
  ])("explains %s with reset %s", (code, reset_at, title, detail) => {
    render(<ProviderWaitNotice session={session({ code, reset_at, provider_name: "Claude" })} />);

    expect(notice()?.textContent).toContain(title);
    expect(notice()?.textContent).toContain(detail);
    // Only the owner can release a hold, so it offers no attempt.
    expect(screen.queryByRole("button") === null).toBe(reset_at === undefined);
    expect(activity).toHaveBeenLastCalledWith({ required: true });
  });

  it("uses general wording without a provider name", () => {
    render(<ProviderWaitNotice session={session({ code: "quota_limited", reset_at: FUTURE })} />);

    expect(notice()?.textContent).toContain("Provider usage limit reached");
  });

  it.each([
    ["no wait", null, IDLE_RECOVERY],
    ["an invalid record", { reset_at: FUTURE }, IDLE_RECOVERY],
    [
      "an active recovery card",
      { code: "quota_limited", reset_at: FUTURE },
      { model: {}, bootstrapSetupError: null },
    ],
  ])("renders nothing with %s", (_name, wait, activeRecovery) => {
    recovery.current = activeRecovery;
    render(<ProviderWaitNotice session={session(wait)} />);

    expect(notice()).toBeNull();
    expect(activity).toHaveBeenLastCalledWith({ required: false });
  });

  it("fails at once while disconnected instead of queuing the request", async () => {
    connection.status = "disconnected";
    request.mockClear();
    render(<ProviderWaitNotice session={session({ code: "quota_limited", reset_at: FUTURE })} />);
    fireEvent.click(screen.getByRole("button", { name: "Try now" }));
    expect((await screen.findByRole("alert")).textContent).toContain("Could not try again");
    expect(request).not.toHaveBeenCalled();
    connection.status = "connected";
  });

  it("requests an attempt, reports a failure and allows another", async () => {
    let fail = (_error: Error) => {};
    request.mockImplementationOnce(() => new Promise((_resolve, reject) => (fail = reject)));
    request.mockResolvedValueOnce({ route_generation: 0, state: "ready" });
    render(<ProviderWaitNotice session={session({ code: "quota_limited", reset_at: FUTURE })} />);

    fireEvent.click(screen.getByRole("button", { name: "Try now" }));

    expect(request).toHaveBeenCalledWith(
      "session.route_action",
      { session_id: "session-1", action: "retry", expected_generation: 0 },
      30000,
    );
    expect((screen.getByRole("button", { name: "Try now" }) as HTMLButtonElement).disabled).toBe(
      true,
    );
    fail(new Error("offline"));
    expect((await screen.findByRole("alert")).textContent).toContain("Could not try again");

    fireEvent.click(screen.getByRole("button", { name: "Try now" }));

    await waitFor(() => expect(screen.getByRole("button", { name: "Try now" })).toBeTruthy());
    expect(screen.queryByRole("alert")).toBeNull();
    expect(request).toHaveBeenCalledTimes(2);
  });
});

describe("ProviderWaitNotice with an automatic resume", () => {
  const waiting = { id: "wait-1", state: "waiting", resume_at: "2999-01-01T00:01:00Z" };

  function renderBoth(wait: Record<string, unknown> | null, quotaResume: unknown) {
    const both = session(wait);
    both.metadata = { ...both.metadata, quota_resume: quotaResume };
    render(
      <>
        <QuotaResumeNotice session={both} />
        <ProviderWaitNotice session={both} />
      </>,
    );
  }

  beforeEach(() => {
    recovery.current = IDLE_RECOVERY;
  });

  it("is the only notice, with both actions", async () => {
    request.mockResolvedValue({ success: true });
    renderBoth({ code: "quota_limited", reset_at: FUTURE }, waiting);

    expect(screen.getAllByRole("status")).toHaveLength(1);
    expect(notice()?.textContent).toContain("Resumes automatically at");
    expect(notice()?.textContent?.match(/usage limit reached/gi)).toHaveLength(1);
    expect(screen.getByRole("button", { name: "Try now" })).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Cancel automatic resume" }));
    await waitFor(() =>
      expect(request).toHaveBeenCalledWith("session.quota_resume.cancel", {
        session_id: "session-1",
        quota_resume_id: "wait-1",
      }),
    );
  });

  it("explains a stopped resume in the same notice", () => {
    renderBoth(
      { code: "quota_limited", reset_at: FUTURE },
      { id: "wait-1", state: "stopped", reason: "not_resumed" },
    );

    expect(screen.getAllByRole("status")).toHaveLength(1);
    expect(notice()?.textContent).toContain("could not resume");
    expect(screen.getByRole("button", { name: "Dismiss" })).toBeTruthy();
  });

  it("leaves the automatic resume its own notice once the provider wait ends", () => {
    renderBoth(null, waiting);

    expect(notice()).toBeNull();
    expect(screen.getByTestId("quota-resume-notice")).toBeTruthy();
  });
});
