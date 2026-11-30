import { memoryHistory } from "@solidjs/router";
import { render } from "@solidjs/testing-library";
import { expect, test, vi } from "vitest";
import { createApp } from "../src/app.tsx";
import { interact } from "./diagnostics.ts";

const stories = [
  "Glyph",
  "Ribbon",
  "Banner",
  "Meter",
  "Segbar",
  "Flag",
  "Avatar",
  "Button",
  "Dialog",
  "Tabs",
  "PillNav",
  "Menu",
  "Icon",
  "Chart",
];

test("the catalogue renders every primitive at both widths", async () => {
  const App = createApp(memoryHistory("/dev/catalogue"));
  const { container } = render(() => <App />);

  await interact("load the catalogue", async () => {
    await vi.waitFor(() => expect(container.querySelector("[data-route=catalogue]")).not.toBeNull(), {
      timeout: 10_000,
    });
  });

  for (const title of stories) {
    const articles = container.querySelectorAll(`article[id^="${title}-"]`);
    expect(articles.length, title).toBeGreaterThan(0);
    for (const article of articles) {
      expect(article.querySelectorAll("[data-width]").length, title).toBe(2);
    }
  }
});
