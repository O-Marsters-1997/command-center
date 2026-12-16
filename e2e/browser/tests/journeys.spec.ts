import { expect, test } from "@playwright/test";
import { BoardPage } from "../pages/board-page";
import { SessionPage } from "../pages/session-page";

test("board to session", async ({ page }) => {
  const board = new BoardPage(page);
  await board.goto();
  await board.openFirstTicket();
  await expect(page).toHaveURL(/\/s\/[^/]+\/[^/]+\/\d+$/);
  await expect(new SessionPage(page).title).toBeVisible();
});

test("two tabs share one stream", async ({ context }) => {
  const [first, second] = [await context.newPage(), await context.newPage()];
  const [a, b] = [new SessionPage(first), new SessionPage(second)];
  await Promise.all([a.goto(), b.goto()]);
  await expect.poll(() => a.said.count()).toBeGreaterThan(0);
  const seen = await a.said.count();
  await expect.poll(() => a.said.count()).toBeGreaterThan(seen);
  await expect.poll(async () => (await b.said.count()) === (await a.said.count())).toBe(true);
});

test("a follow-up streams a reply into the conversation", async ({ page }) => {
  const session = new SessionPage(page);
  await session.goto();
  await expect(session.said.first()).toBeVisible();
  const before = await session.said.count();
  await session.sendFollowUp("please add tests");
  await expect(session.prompt).toHaveValue("");
  await expect.poll(() => session.said.count()).toBeGreaterThan(before);
});

test("the rail survives navigation", async ({ page }) => {
  const board = new BoardPage(page);
  await board.goto();
  await expect(board.rail.links.first()).toBeVisible();
  await board.rail.markNode();
  await board.rail.links.first().click();
  await expect(page).toHaveURL(/\/s\//);
  expect(await board.rail.isMarked()).toBe(true);
});

test("settings opens over the page and closes back to it without remounting either", async ({ page }) => {
  const board = new BoardPage(page);
  await board.goto();
  await expect(board.rail.links.first()).toBeVisible();
  await board.rail.markNode();
  const main = page.locator("#main");
  await main.evaluate((el) => Object.assign(el, { sameNode: true }));

  await page.evaluate(() => {
    const a = Object.assign(document.createElement("a"), { href: "/settings", textContent: "open settings" });
    document.body.append(a);
    a.click();
  });
  const overlay = page.locator("[data-component=overlay]");
  await expect(overlay).toBeVisible();
  await expect(page).toHaveURL(/\/settings$/);
  await page.keyboard.press("Escape");
  await expect(overlay).toHaveCount(0);
  await expect(page).toHaveURL(/\/tickets$/);

  expect(await board.rail.isMarked()).toBe(true);
  expect(await main.evaluate((el) => "sameNode" in el)).toBe(true);
});

test("loading /settings directly shows the overlay and Escape leaves it", async ({ page }) => {
  await page.goto("/settings");
  const overlay = page.locator("[data-component=overlay]");
  await expect(overlay).toBeVisible();
  await expect(new BoardPage(page).rail.root).toBeAttached();
  await page.keyboard.press("Escape");
  await expect(overlay).toHaveCount(0);
});

test("the rail groups sessions and the collapse survives a reload", async ({ page }) => {
  const board = new BoardPage(page);
  await board.goto();
  await expect(board.rail.links.first()).toBeVisible();
  expect(await board.rail.groupKeys()).toContain("running");
  await expect(board.rail.scopeSummary).toBeVisible();

  await board.rail.collapseToggle.click();
  expect(await board.rail.isCollapsed()).toBe(true);
  await page.reload();
  await expect(board.rail.links.first()).toBeAttached();
  expect(await board.rail.isCollapsed()).toBe(true);
});

test("a verb shows pending, then its outcome after the tick", async ({ page }) => {
  const session = new SessionPage(page);
  await session.goto();
  await session.kill();
  await expect(session.queued).toBeVisible();
  await expect(session.queued).toHaveCount(0);
  await expect(session.agentRunning).toHaveCount(0);
});
