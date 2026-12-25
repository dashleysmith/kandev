// Filename starts with "mobile-" so this runs on the mobile-chrome project.
import { test, expect } from "../../fixtures/test-base";
import { assertNoDocumentHorizontalOverflow } from "../../helpers/layout-assertions";
import {
  createQuotaResumeProfile,
  QUOTA_FAILURE_ENV,
  QUOTA_RESUME_PROMPT,
  stopAtUsageLimit,
} from "../../helpers/quota-resume";
import { dwell } from "../../helpers/causal-waits";

test("cancels a wait for the quota reset on a phone", async ({
  testPage,
  apiClient,
  seedData,
  backend,
  prCapture,
}) => {
  test.setTimeout(240_000);
  await backend.restart(QUOTA_FAILURE_ENV);
  try {
    const profile = await createQuotaResumeProfile(testPage, apiClient, "Mobile quota resume");
    await prCapture.screenshot("quota-reset-resume-mobile-option", {
      caption: "The profile option on a phone",
    });
    const { session } = await stopAtUsageLimit(testPage, apiClient, seedData, profile.id, 10);
    const notice = session.activeChat().getByTestId("quota-resume-notice");
    await expect(notice).toHaveAttribute("data-state", "waiting", { timeout: 20_000 });
    await assertNoDocumentHorizontalOverflow(testPage, "quota resume notice");
    const cancel = notice.getByRole("button", { name: "Cancel automatic resume" });
    expect((await cancel.boundingBox())?.height).toBeGreaterThanOrEqual(44);
    await prCapture.screenshot("quota-reset-resume-mobile", {
      caption: "The wait for the quota reset on a phone",
    });

    await cancel.tap();
    await expect(notice).toBeHidden();
    await dwell(testPage, 75_000, "negative-assertion", "the cancelled wait would have resumed");
    await expect(session.chat.getByText(QUOTA_RESUME_PROMPT, { exact: true })).toHaveCount(0);
  } finally {
    await backend.restart();
  }
});
