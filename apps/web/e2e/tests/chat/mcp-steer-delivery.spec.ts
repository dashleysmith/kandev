import { randomUUID } from "node:crypto";

import type { Page } from "@playwright/test";

import { expect, test } from "../../fixtures/test-base";
import type { SeedData } from "../../fixtures/test-base";
import type { ApiClient } from "../../helpers/api-client";
import { seedRunningGeneratingSession } from "../../helpers/generating-session";
import { registerSeparateQueueRows } from "../../helpers/message-queue-settings";

registerSeparateQueueRows(test);

type ToolResult = Record<string, unknown>;

/** Connects a script to the external MCP endpoint and returns its tool caller. */
async function connectExternalMcp(baseUrl: string) {
  const headers: Record<string, string> = {
    "Content-Type": "application/json",
    Accept: "application/json, text/event-stream",
  };
  let id = 0;
  const request = async (method: string, params: unknown) => {
    const response = await fetch(`${baseUrl}/mcp`, {
      method: "POST",
      headers,
      body: JSON.stringify({ jsonrpc: "2.0", id: ++id, method, params }),
    });
    expect(response.ok, `${method} answered ${response.status}`).toBeTruthy();
    const session = response.headers.get("mcp-session-id");
    if (session) headers["Mcp-Session-Id"] = session;
    const body = await response.text();
    const data = body.split("\n").find((line) => line.startsWith("data:"));
    return JSON.parse(data ? data.slice("data:".length) : body);
  };
  await request("initialize", {
    protocolVersion: "2025-03-26",
    capabilities: {},
    clientInfo: { name: "e2e-script", version: "1.0.0" },
  });
  return async (name: string, args: ToolResult): Promise<ToolResult> => {
    const { result } = await request("tools/call", { name, arguments: args });
    const text = result.content[0].text as string;
    expect(result.isError ?? false, text).toBe(false);
    return JSON.parse(text);
  };
}

async function startBusyTask(
  testPage: Page,
  apiClient: ApiClient,
  seedData: SeedData,
  baseUrl: string,
) {
  const { session, taskId, sessionId } = await seedRunningGeneratingSession(
    testPage,
    apiClient,
    seedData,
    "MCP message to a running turn",
    { startWithGeneratingTurn: true },
  );
  const callTool = await connectExternalMcp(baseUrl);
  const listed = await callTool("list_task_sessions_kandev", { task_id: taskId });
  const target = (listed.sessions as ToolResult[]).find((row) => row.session_id === sessionId);
  const send = (content: string, extra: ToolResult = {}) =>
    callTool("send_task_message_kandev", {
      task_id: taskId,
      session_id: sessionId,
      session_incarnation_id: target?.session_incarnation_id,
      client_message_id: randomUUID(),
      content,
      ...extra,
    });
  return { chat: session.activeChat(), send };
}

test.describe("MCP message to a running turn", () => {
  test.describe.configure({ retries: 0 });

  test.beforeAll(async ({ backend }) => {
    await backend.restart({ KANDEV_FEATURES_CLAUDE_MID_TURN_STEERING: "true" });
  });

  test.afterAll(async ({ backend }) => {
    await backend.restart();
  });

  test("sends a message into the turn on request", async ({
    testPage,
    apiClient,
    seedData,
    backend,
  }) => {
    test.setTimeout(120_000);
    const { chat, send } = await startBusyTask(testPage, apiClient, seedData, backend.baseUrl);

    const steered = await send("use the other branch", { delivery_mode: "steer" });

    expect(steered.steer_status).toBe("sent");
    await expect(chat.getByTestId("user-message-steer-status")).toHaveText(
      "Sent. The agent has not confirmed it.",
      { timeout: 15_000 },
    );
    await expect(
      chat.getByTestId("user-message-bubble").filter({ hasText: "use the other branch" }),
    ).toHaveCount(1);
    await expect(chat.getByTestId("queue-chip")).not.toBeVisible();
  });

  test("queues by default and keeps a later steer behind it", async ({
    testPage,
    apiClient,
    seedData,
    backend,
  }) => {
    test.setTimeout(120_000);
    const { chat, send } = await startBusyTask(testPage, apiClient, seedData, backend.baseUrl);

    const queued = await send("then run the tests");
    expect(queued.steer_status).toBeUndefined();
    await expect(chat.getByTestId("queue-chip")).toBeVisible({ timeout: 10_000 });

    const steered = await send("use the other branch", { delivery_mode: "steer" });
    expect(steered.steer_status).toBeUndefined();
    expect(steered.deferred).toBe(true);
    await expect(chat.getByTestId("user-message-steer-status")).toHaveCount(0);
  });
});
