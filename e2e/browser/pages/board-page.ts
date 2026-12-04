import type { Locator, Page } from "@playwright/test";
import { Rail } from "./rail";

export class BoardPage {
  readonly rail: Rail;
  readonly tickets: Locator;

  constructor(private readonly page: Page) {
    this.rail = new Rail(page);
    this.tickets = page.locator("[data-ref]");
  }

  goto() {
    return this.page.goto("/tickets");
  }

  openFirstTicket() {
    return this.tickets.first().click();
  }
}
