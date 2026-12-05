import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../.storybook/why.ts";
import { RunMark } from "./run-mark.tsx";

const meta = {
  title: "RunMark",
  component: RunMark,
  tags: ["autodocs"],
} satisfies Meta<typeof RunMark>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Default: Story = {
  args: { children: "Run 2" },
  parameters: why("where one agent run ends and the next begins in a long transcript."),
};
