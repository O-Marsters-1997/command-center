import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../.storybook/why.ts";
import { Kpi } from "./kpi.tsx";
import { KpiStrip } from "./kpi-strip.tsx";

const meta = {
  title: "KpiStrip",
  component: KpiStrip,
  tags: ["autodocs"],
} satisfies Meta<typeof KpiStrip>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Default: Story = {
  args: {
    cols: 3,
    children: (
      <>
        <Kpi label="Merged" value="42" sub="this week" />
        <Kpi label="Median cycle" value="3.2" unit="h" />
        <Kpi label="Spend" value="$18.40" />
      </>
    ),
  },
  parameters: why("a page opens with a few headline figures side by side."),
};
