import { test } from "../../fixtures/test-base";
import {
  ACP_V2_STEER_OUTCOMES,
  ACP_V2_STEERING_ENV,
  expectAcpV2SteerOutcome,
} from "../../helpers/acp-v2-steering";

test.describe("ACP v2 message during a turn (mobile)", () => {
  test.describe.configure({ retries: 0 });

  test.beforeAll(async ({ backend }) => {
    await backend.restart(ACP_V2_STEERING_ENV);
  });

  test.afterAll(async ({ backend }) => {
    await backend.restart();
  });

  for (const outcome of ACP_V2_STEER_OUTCOMES) {
    test(`shows that the agent took it in ${outcome.name}`, async ({
      testPage,
      apiClient,
      seedData,
    }) => {
      test.setTimeout(120_000);
      await expectAcpV2SteerOutcome(testPage, apiClient, seedData, outcome);
    });
  }
});
