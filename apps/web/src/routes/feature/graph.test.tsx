import { render } from "@solidjs/testing-library";
import { flush } from "solid-js";
import { expect, test } from "vitest";
import type { Group, Row } from "@cc/wire/view.ts";
import { FeatureGraph } from "./graph.tsx";

const row = (over: Partial<Row> & { url: string }): Row =>
  ({
    ref: over.url,
    title: `title ${over.url}`,
    label: "running",
    detail: "",
    glyph: "running",
    alive: false,
    blocking: [],
    wave_depth: 0,
    after: [],
    pr_number: 0,
    checks_passed: 0,
    checks_total: 0,
    session_path: `/s/${over.url}`,
    ...over,
  }) as Row;

const groups = [
  { root: null, children: [row({ url: "a", glyph: "done" }), row({ url: "b", blocking: ["a"], wave_depth: 1 }), row({ url: "c", blocking: ["b"], wave_depth: 2 })] },
] as unknown as Group[];

test("edges are solid once the blocker merged and dashed while it waits", () => {
  const { container } = render(() => <FeatureGraph groups={groups} waves={[]} />);
  const dashed = [...container.querySelectorAll("path")].map((p) => p.hasAttribute("stroke-dasharray"));
  expect(dashed).toEqual([false, true]);
});

test("J and K move between nodes and Enter opens the panel", () => {
  const { container } = render(() => <FeatureGraph groups={groups} waves={[]} />);
  const nodes = [...container.querySelectorAll<HTMLElement>("[data-node]")];
  nodes[0]?.focus();
  nodes[0]?.dispatchEvent(new KeyboardEvent("keydown", { key: "j", bubbles: true }));
  expect(document.activeElement).toBe(nodes[1]);
  nodes[1]?.dispatchEvent(new KeyboardEvent("keydown", { key: "k", bubbles: true }));
  expect(document.activeElement).toBe(nodes[0]);

  nodes[1]?.dispatchEvent(new KeyboardEvent("keydown", { key: "Enter", bubbles: true }));
  flush();
  expect(container.querySelector("aside[aria-label=ticket]")?.textContent).toContain("title b");
});
