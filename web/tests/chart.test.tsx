import { render } from "@solidjs/testing-library";
import { expect, test, vi } from "vitest";
import { Trend } from "../src/ui/chart.stories.tsx";
import { interact } from "./diagnostics.ts";

test("the chart mounts an svg into its own node", async () => {
  const { container } = render(() => <Trend />);
  await interact("mount the chart", async () => {
    await vi.waitFor(() => expect(container.querySelector("svg")).not.toBeNull());
  });
});
