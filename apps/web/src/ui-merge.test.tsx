import { button } from "@cc/ui/button.tsx";
import { tv } from "@cc/ui/tv.ts";
import { expect, test } from "vitest";

const tones = { default: "text-fg", primary: "text-accent-on", ghost: "text-muted", danger: "text-s-failed-ink" } as const;

test.each(Object.entries(tones))("button %s keeps text-ui beside %s", (variant, colour) => {
  const classes = button({ variant: variant as keyof typeof tones }).split(" ");
  expect(classes).toContain("text-ui");
  expect(classes).toContain(colour);
});

test("rounded-sm and rounded-composer merge to one", () => {
  const box = tv({ base: "rounded-sm", variants: { v: { d: "rounded-composer" } } });
  expect(box({ v: "d" })).toBe("rounded-composer");
});
