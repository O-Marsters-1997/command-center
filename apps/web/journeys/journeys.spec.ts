import { expect, test } from "@playwright/test";

const session = "/s/acme/api/1";

test("board to session", async ({ page }) => {
  await page.goto("/tickets");
  await page.locator("[data-ref]").first().click();
  await expect(page).toHaveURL(/\/s\/[^/]+\/[^/]+\/\d+$/);
  await expect(page.locator(".session-ref")).toBeVisible();
});

test("two tabs share one stream", async ({ context }) => {
  const [first, second] = [await context.newPage(), await context.newPage()];
  for (const tab of [first, second]) await tab.goto(session);
  const count = (tab: typeof first) => tab.locator(".line-say").count();
  await expect.poll(() => count(first)).toBeGreaterThan(0);
  const seen = await count(first);
  await expect.poll(() => count(first)).toBeGreaterThan(seen);
  await expect.poll(async () => (await count(second)) === (await count(first))).toBe(true);
});

test("a follow-up streams a reply into the conversation", async ({ page }) => {
  await page.goto(session);
  const said = page.locator(".line-say");
  await expect(said.first()).toBeVisible();
  const before = await said.count();
  const prompt = page.getByLabel("follow-up prompt");
  await prompt.fill("please add tests");
  await page.getByRole("button", { name: "Send" }).click();
  await expect(prompt).toHaveValue("");
  await expect.poll(() => said.count()).toBeGreaterThan(before);
});

test("the rail survives navigation", async ({ page }) => {
  await page.goto("/tickets");
  const rail = page.locator("#rail");
  await expect(rail.locator("a[data-rail-link]").first()).toBeVisible();
  await rail.evaluate((el) => Object.assign(el, { sameNode: true }));
  await rail.locator("a[data-rail-link]").first().click();
  await expect(page).toHaveURL(/\/s\//);
  expect(await rail.evaluate((el) => "sameNode" in el)).toBe(true);
});

test("a verb shows pending, then its outcome after the tick", async ({ page }) => {
  await page.goto(session);
  await page.getByRole("button", { name: "kill" }).click();
  await page.getByRole("button", { name: "Confirm" }).click();
  await expect(page.getByText("queued", { exact: true })).toBeVisible();
  await expect(page.getByText("queued", { exact: true })).toHaveCount(0);
  await expect(page.locator(".session-meta .badge")).not.toContainText("Agent running");
});
