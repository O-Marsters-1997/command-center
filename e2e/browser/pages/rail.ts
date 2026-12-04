import type { Locator, Page } from "@playwright/test";

export class Rail {
  readonly root: Locator;
  readonly links: Locator;

  constructor(page: Page) {
    this.root = page.locator("#rail");
    this.links = this.root.locator("a[data-rail-link]");
  }

  async markNode() {
    await this.root.evaluate((el) => Object.assign(el, { sameNode: true }));
  }

  isMarked() {
    return this.root.evaluate((el) => "sameNode" in el);
  }
}
