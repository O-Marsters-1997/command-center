import { defineChart, dot, lineY } from "@tanstack/charts";
import { scaleLinear } from "@tanstack/charts/scales/linear";
import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../.storybook/why.ts";
import { Chart } from "./chart.tsx";

const meta = {
  title: "Chart",
  component: Chart,
  tags: ["autodocs"],
} satisfies Meta<typeof Chart>;
export default meta;

type Story = StoryObj<typeof meta>;

const rows = [3, 5, 4, 8, 6, 9, 7].map((value, week) => ({ week, value }));

const trend = defineChart({
  marks: [
    lineY(rows, { x: "week", y: "value", stroke: "var(--color-chart-1)", strokeWidth: 2 }),
    dot(rows, { x: "week", y: "value", r: 4, fill: "var(--color-chart-1)" }),
  ],
  scales: { x: { scale: scaleLinear }, y: { scale: scaleLinear, nice: true, grid: true } },
});

export const Trend: Story = {
  args: { definition: trend, label: "Weekly trend", aspectRatio: 3 },
  parameters: why("a weekly series on the chart-1 token, the shape every insights chart takes."),
};

export const FixedHeight: Story = {
  args: { definition: trend, label: "Weekly trend", height: 200 },
  parameters: why("a chart whose height is fixed while its width follows the card, as insights draws them."),
};
