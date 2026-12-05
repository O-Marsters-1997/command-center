import type { Locator, Page } from "@playwright/test";

export class Rail {
  readonly root: Locator;
  readonly links: Locator;
  readonly groups: Locator;
  readonly collapseToggle: Locator;
  readonly scopeSummary: Locator;
  readonly menuButton: Locator;
  private readonly page: Page;

  constructor(page: Page) {
    this.page = page;
    this.root = page.locator("#rail");
    this.links = this.root.locator("a[data-rail-link]");
    this.groups = this.root.locator("details[data-rail-key]");
    this.collapseToggle = page.getByRole("button", { name: "Collapse the rail" });
    this.scopeSummary = page.locator("#sidebar-head summary");
    this.menuButton = page.getByRole("button", { name: /^(Open|Close) menu$/ });
  }

  async markNode() {
    await this.root.evaluate((el) => Object.assign(el, { sameNode: true }));
  }

  isMarked() {
    return this.root.evaluate((el) => "sameNode" in el);
  }

  groupKeys() {
    return this.groups.evaluateAll((els) => els.map((el) => el.getAttribute("data-rail-key")));
  }

  isCollapsed() {
    return this.page.locator("#sidebar").evaluate((el) => el.closest("[data-collapsed]") !== null);
  }
}
