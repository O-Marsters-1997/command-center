import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../.storybook/why.ts";
import { Kpi } from "./kpi.tsx";

const meta = {
  title: "Kpi",
  component: Kpi,
  tags: ["autodocs"],
  decorators: [(Story) => <dl class="m-0"><Story /></dl>],
} satisfies Meta<typeof Kpi>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Default: Story = {
  args: { label: "Median cycle", value: "3.2", unit: "h", sub: "down from 4.1h" },
  parameters: why("one headline figure needs its label, a unit and a comparison line."),
};
