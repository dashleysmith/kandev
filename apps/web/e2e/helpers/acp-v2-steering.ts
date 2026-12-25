import type { Page } from "@playwright/test";

import { expect } from "../fixtures/test-base";
import type { SeedData } from "../fixtures/test-base";
import type { ApiClient } from "./api-client";
import { seedRunningGeneratingSession } from "./generating-session";
import { typeWhileBusy } from "./type-while-busy";

/** What an ACP v2 agent can do with a prompt that arrives during its turn. */
export const ACP_V2_STEER_OUTCOMES = [
  {
    name: "during the turn",
    prompt: "/e2e:acp-v2-steer-in-turn",
    status: "in_turn",
    label: "Taken in during the turn",
  },
  {
    name: "after the turn",
    prompt: "/e2e:acp-v2-steer-after-turn",
    status: "after_turn",
    label: "Taken in after the turn",
  },
] as const;

export const ACP_V2_STEERING_ENV = {
  E2E_MOCK_AGENT_ACP_V2: "true",
  KANDEV_FEATURES_CLAUDE_MID_TURN_STEERING: "true",
};

/**
 * Sends a message while the agent works and checks that the page shows when the
 * agent took it in, that the agent got it once, and that one turn end follows.
 */
export async function expectAcpV2SteerOutcome(
  testPage: Page,
  apiClient: ApiClient,
  seedData: SeedData,
  outcome: (typeof ACP_V2_STEER_OUTCOMES)[number],
) {
  const { session } = await seedRunningGeneratingSession(
    testPage,
    apiClient,
    seedData,
    `ACP v2 message taken in ${outcome.name}`,
    { predecessorPrompt: outcome.prompt, startWithGeneratingTurn: true },
  );
  const chat = session.activeChat();
  await expect(chat.getByText("Working on the first message.")).toBeVisible({ timeout: 30_000 });

  const editor = chat.locator(".tiptap.ProseMirror:visible");
  await typeWhileBusy(testPage, editor, "use the other branch");
  await testPage.getByTestId("submit-message-button").click();

  const status = chat.getByTestId("user-message-steer-status");
  await expect(status).toHaveAttribute("data-status", outcome.status, { timeout: 15_000 });
  await expect(status).toHaveText(outcome.label);
  await expect(status).toBeInViewport();
  await session.waitForChatIdle({ timeout: 30_000 });
  await expect(chat.getByText("The agent got the second message.")).toHaveCount(1);
  await expect(
    chat.getByTestId("user-message-bubble").filter({ hasText: "use the other branch" }),
  ).toHaveCount(1);
  await expect(testPage.getByTestId("queue-chip")).not.toBeVisible();
}
