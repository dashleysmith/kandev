import { expect, type Page } from "@playwright/test";
import type { SeedData } from "../fixtures/test-base";
import type { SessionPage } from "../pages/session-page";
import type { ApiClient } from "./api-client";
import { openTaskSession } from "./session";

/** The mock provider has no quota rule, so its failures are classified by injection. */
export const QUOTA_FAILURE_ENV = { KANDEV_PROVIDER_FAILURES: "mock-agent:quota_limited" };

export const QUOTA_RESUME_PROMPT =
  "Your previous turn was interrupted because the provider's usage limit was reached. " +
  "The limit has reset. Check what is already done before you repeat anything, then continue.";

/** Creates a mock profile and switches the option on in its settings page. */
export async function createQuotaResumeProfile(page: Page, apiClient: ApiClient, name: string) {
  const { agents } = await apiClient.listAgents();
  const mockAgent = agents.find((agent) => agent.name === "mock-agent");
  if (!mockAgent) throw new Error("mock-agent is not available in the e2e profile");
  const profile = await apiClient.createAgentProfile(mockAgent.id, name, { model: "mock-fast" });

  await page.goto(`/settings/agents/${mockAgent.name}/profiles/${profile.id}`);
  const option = page.getByRole("switch", { name: "Resume after quota reset" });
  await expect(option).not.toBeChecked({ timeout: 15_000 });
  await option.click();
  await page
    .getByRole("button", { name: /^Save( changes)?$/i })
    .first()
    .click();
  await expect(page.getByText(/unsaved changes/i)).toBeHidden({ timeout: 15_000 });
  await page.reload();
  await expect(option).toBeChecked({ timeout: 15_000 });
  await option.evaluate((element) => element.scrollIntoView({ block: "center" }));
  return profile;
}

/** Runs a first turn, then stops the second one at a limit that resets in `seconds`. */
export async function stopAtUsageLimit(
  page: Page,
  apiClient: ApiClient,
  seedData: SeedData,
  profileId: string,
  seconds: number,
): Promise<{ session: SessionPage; prompt: string }> {
  const task = await apiClient.createTaskWithAgent(
    seedData.workspaceId,
    "Quota reset resume",
    profileId,
    {
      description: "/e2e:simple-message",
      workflow_id: seedData.workflowId,
      workflow_step_id: seedData.startStepId,
      repository_ids: [seedData.repositoryId],
    },
  );
  const session = await openTaskSession(page, task.id);
  await expect(session.chat.getByText("simple mock response", { exact: false })).toBeVisible({
    timeout: 45_000,
  });
  await session.waitForChatIdle({ timeout: 30_000 });
  const prompt = `/usage-limit:${seconds}`;
  await session.sendMessageViaButton(prompt);
  return { session, prompt };
}
