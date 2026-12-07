import { flush } from "solid-js";
import { cleanup, fireEvent, render } from "@solidjs/testing-library";
import { afterEach, expect, test, vi } from "vitest";
import { LaunchBar } from "@cc/ui/launch-bar.tsx";
import type { LaunchFeature, Launcher } from "@cc/wire/viewkit.ts";

const feature = (name: string): LaunchFeature => ({
  name,
  title: name,
  project: { name: "cc" },
  path: `/f/${name}/launch`,
  now: 1,
  on_unlock: 0,
  tickets: 3,
  waves: 2,
  meta: "3 tickets · 1 ready now · 2 waves",
});
const ready: Launcher = {
  project: "cc",
  placeholder: "Launch a feature…",
  hint: "2 ready",
  note: "",
  track_repo: false,
  features: [feature("stream"), feature("settled")],
};

afterEach(cleanup);

function setup(launcher: Launcher) {
  const onLaunch = vi.fn();
  const onTrack = vi.fn();
  const { container } = render(() => <LaunchBar launcher={launcher} onLaunch={onLaunch} onTrack={onTrack} />);
  const input = container.querySelector("input")!;
  return { container, input, onLaunch, onTrack };
}

test("typing filters the ready features and Enter launches the top match", () => {
  const { container, input, onLaunch } = setup(ready);
  fireEvent.focus(input);
  flush();
  expect(container.querySelectorAll("[role=option]")).toHaveLength(2);

  fireEvent.input(input, { target: { value: "sett" } });
  flush();
  expect(container.querySelectorAll("[role=option]")).toHaveLength(1);

  fireEvent.keyDown(input, { key: "Enter" });
  expect(onLaunch).toHaveBeenCalledWith(ready.features[1]);
});

test("Escape closes the list", () => {
  const { container, input } = setup(ready);
  fireEvent.focus(input);
  flush();
  fireEvent.keyDown(input, { key: "Escape" });
  flush();
  expect(container.querySelector("[role=listbox]")).toBeNull();
});

test("with no project, Enter tracks the typed repo", () => {
  const { input, onTrack, onLaunch } = setup({ ...ready, project: "", track_repo: true, features: [] });
  fireEvent.input(input, { target: { value: " o/r " } });
  flush();
  fireEvent.keyDown(input, { key: "Enter" });
  expect(onTrack).toHaveBeenCalledWith("o/r");
  expect(onLaunch).not.toHaveBeenCalled();
});
