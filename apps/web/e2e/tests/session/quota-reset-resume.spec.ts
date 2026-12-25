import { test, expect } from "../../fixtures/test-base";
import {
  createQuotaResumeProfile,
  QUOTA_FAILURE_ENV,
  QUOTA_RESUME_PROMPT,
  stopAtUsageLimit,
} from "../../helpers/quota-resume";

test.describe("resume after a quota reset", () => {
  test.describe.configure({ retries: 0 });

  test("waits through a restart and continues the conversation once", async ({
    testPage,
    apiClient,
    seedData,
    backend,
    prCapture,
  }) => {
    test.setTimeout(300_000);
    await backend.restart(QUOTA_FAILURE_ENV);
    try {
      const profile = await createQuotaResumeProfile(testPage, apiClient, "Quota resume");
      await prCapture.screenshot("quota-reset-resume-option", {
        caption: "The profile option in the settings",
      });
      const resetSeconds = 60;
      const { session, prompt } = await stopAtUsageLimit(
        testPage,
        apiClient,
        seedData,
        profile.id,
        resetSeconds,
      );
      const stoppedAt = Date.now();
      const notice = session.activeChat().getByTestId("quota-resume-notice");
      await expect(notice).toHaveAttribute("data-state", "waiting", { timeout: 20_000 });
      const noticeText = await notice.innerText();
      expect(noticeText).toContain("Resumes automatically at");
      await prCapture.screenshot("quota-reset-resume-waiting", {
        caption: "A session that waits for the quota reset",
      });

      await backend.restart();
      await testPage.reload();
      await session.waitForLoad();
      expect(await notice.innerText()).toBe(noticeText);

      const resumeMessage = session.chat.getByText(QUOTA_RESUME_PROMPT, { exact: true });
      await expect(resumeMessage).toHaveCount(0);
      await expect(resumeMessage).toBeVisible({ timeout: 180_000 });
      expect(Date.now() - stoppedAt).toBeGreaterThan((resetSeconds + 55) * 1000);
      await expect(notice).toBeHidden();
      await session.waitForChatIdle({ timeout: 60_000 });

      await testPage.reload();
      await session.waitForLoad();
      await expect(resumeMessage).toHaveCount(1);
      await expect(session.chat.getByText(prompt, { exact: true })).toHaveCount(1);
      await expect(notice).toHaveCount(0);
      await prCapture.screenshot("quota-reset-resume-resumed", {
        caption: "The conversation after the quota reset",
      });
    } finally {
      await backend.restart();
    }
  });
});
