import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { TaskSession } from "@/lib/types/http";
import { formatDateTime, formatTime } from "@/lib/i18n/formats";
import { QuotaResumeNotice } from "./quota-resume-notice";

const mocks = vi.hoisted(() => ({ request: vi.fn(), toast: vi.fn() }));

vi.mock("@/lib/ws/connection", () => ({
  getWebSocketClient: () => ({ request: mocks.request }),
}));
vi.mock("@/components/toast-provider", () => ({ useToast: () => ({ toast: mocks.toast }) }));

const NOTICE = "quota-resume-notice";
const NOW = new Date(2026, 11, 24, 17, 0);
const LATER_TODAY = new Date(2026, 11, 24, 20, 1);

function renderRecord(quotaResume: unknown) {
  const session = { id: "session-1", metadata: { quota_resume: quotaResume } };
  render(<QuotaResumeNotice session={session as unknown as TaskSession} />);
}

beforeEach(() => {
  vi.useFakeTimers({ toFake: ["Date"], now: NOW });
  mocks.request.mockResolvedValue({ success: true });
});

afterEach(() => {
  cleanup();
  vi.useRealTimers();
  vi.clearAllMocks();
});

describe("QuotaResumeNotice", () => {
  it("shows the resume time and cancels that wait", async () => {
    renderRecord({ id: "wait-1", state: "waiting", resume_at: LATER_TODAY.toISOString() });

    expect(screen.getByTestId(NOTICE).textContent).toContain(formatTime(LATER_TODAY));
    fireEvent.click(screen.getByRole("button", { name: "Cancel automatic resume" }));
    await waitFor(() =>
      expect(mocks.request).toHaveBeenCalledWith("session.quota_resume.cancel", {
        session_id: "session-1",
        quota_resume_id: "wait-1",
      }),
    );
    expect(mocks.toast).not.toHaveBeenCalled();
  });

  it("adds the date when the session resumes on another day", () => {
    const nextWeek = new Date(2026, 11, 30, 9, 1);
    renderRecord({ id: "wait-1", state: "waiting", resume_at: nextWeek.toISOString() });
    expect(screen.getByTestId(NOTICE).textContent).toContain(formatDateTime(nextWeek));
  });

  it("keeps the notice and reports a failed cancel", async () => {
    mocks.request.mockRejectedValue(new Error("offline"));
    renderRecord({ id: "wait-1", state: "waiting", resume_at: LATER_TODAY.toISOString() });
    fireEvent.click(screen.getByTestId("quota-resume-end"));
    await waitFor(() => expect(mocks.toast).toHaveBeenCalledTimes(1));
    expect(screen.getByTestId(NOTICE)).toBeTruthy();
  });

  it.each([
    ["no_new_reset_time", "without a new reset time"],
    ["not_resumed", "could not resume"],
    ["delivery_unknown", "could not confirm"],
  ])("explains why it stopped: %s", (reason, text) => {
    renderRecord({ id: "wait-1", state: "stopped", reason });
    expect(screen.getByTestId(NOTICE).textContent).toContain(text);
    expect(screen.getByRole("button", { name: "Dismiss" })).toBeTruthy();
  });

  it.each([
    ["absent", undefined],
    ["cleared", null],
    ["sending", { id: "wait-1", state: "sending", resume_at: LATER_TODAY.toISOString() }],
    ["resumed", { id: "wait-1", state: "resumed", resume_at: LATER_TODAY.toISOString() }],
    ["without a time", { id: "wait-1", state: "waiting" }],
    ["with an invalid time", { id: "wait-1", state: "waiting", resume_at: "soon" }],
    ["with an unknown reason", { id: "wait-1", state: "stopped", reason: "other" }],
  ])("shows nothing for a record that is %s", (_name, record) => {
    renderRecord(record);
    expect(screen.queryByTestId(NOTICE)).toBeNull();
  });
});
