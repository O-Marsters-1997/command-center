import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../.storybook/why.ts";
import { SpendFigure } from "./spend-figure.tsx";

const meta = {
  title: "SpendFigure",
  component: SpendFigure,
  tags: ["autodocs"],
} satisfies Meta<typeof SpendFigure>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Fitted: Story = {
  args: { spend: { pct: "4.2%", usd: "$12.40", estimated: false, calibrating: false } },
  parameters: why("the weekly share is the figure; dollars are secondary."),
};

export const Estimated: Story = {
  args: { spend: { pct: "~4.2%", usd: "$12.40", estimated: true, calibrating: false } },
  parameters: why("a share estimated from the plan is marked until the fit has enough readings."),
};

export const Calibrating: Story = {
  args: { spend: { pct: "Calibrating", usd: "$12.40", estimated: false, calibrating: true } },
  parameters: why("with no plan and no fit, the dollars are the only number shown."),
};
