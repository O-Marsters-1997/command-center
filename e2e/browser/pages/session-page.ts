import type { Locator, Page } from "@playwright/test";

export class SessionPage {
  readonly title: Locator;
  readonly said: Locator;
  readonly prompt: Locator;
  readonly agentRunning: Locator;
  readonly queued: Locator;

  constructor(private readonly page: Page) {
    const article = page.getByRole("article");
    this.title = article.getByRole("heading", { level: 1 });
    this.said = page.locator(".line-say");
    this.prompt = page.getByLabel("follow-up prompt");
    this.agentRunning = article.getByText("Agent running");
    this.queued = article.getByText("queued", { exact: true });
  }

  goto() {
    return this.page.goto("/s/acme/api/1");
  }

  async sendFollowUp(text: string) {
    await this.prompt.fill(text);
    await this.page.getByRole("button", { name: "Send" }).click();
  }

  async kill() {
    await this.page.getByRole("button", { name: "kill" }).click();
    await this.page.getByRole("button", { name: "Confirm" }).click();
  }
}
