import { defineChart, dot, lineY } from "@tanstack/charts";
import { scaleLinear } from "@tanstack/charts/scales/linear";
import { Chart } from "./chart.tsx";

export default { title: "Chart", component: Chart };

const rows = [3, 5, 4, 8, 6, 9, 7].map((value, week) => ({ week, value }));

const trend = defineChart({
  marks: [
    lineY(rows, { x: "week", y: "value", stroke: "var(--color-viz)", strokeWidth: 2 }),
    dot(rows, { x: "week", y: "value", r: 4, fill: "var(--color-viz)" }),
  ],
  scales: { x: { scale: scaleLinear }, y: { scale: scaleLinear, nice: true, grid: true } },
});

export const Trend = () => <Chart definition={trend} label="Weekly trend" aspectRatio={3} />;
