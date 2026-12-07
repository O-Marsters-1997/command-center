import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../.storybook/why.ts";
import { SectionHead } from "./section-head.tsx";

const meta = {
  title: "SectionHead",
  component: SectionHead,
  tags: ["autodocs"],
} satisfies Meta<typeof SectionHead>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Default: Story = {
  args: { title: "Needs you", count: 3, aside: "updated now" },
  parameters: why("a section names itself, says how many rows follow and carries a note at the far edge."),
};
