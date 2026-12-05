import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../.storybook/why.ts";
import { ToolGroup } from "./tool-group.tsx";
import { ToolRow } from "./tool-row.tsx";

const rows = [
  { verb: "Read", target: "apps/server/internal/loop/drain.go" },
  { verb: "Edit", target: "apps/server/internal/loop/drain.go", meta: "+14 −3" },
  { verb: "Ran", target: "go test ./apps/server/internal/loop/..." },
];

const meta = {
  title: "ToolGroup",
  component: ToolGroup,
  tags: ["autodocs"],
  args: {
    summary: "Edited 2 files, ran 1 command",
    tail: rows.slice(-2).map((r) => <ToolRow {...r} />),
    children: rows.map((r) => <ToolRow {...r} />),
  },
} satisfies Meta<typeof ToolGroup>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Default: Story = {
  parameters: why("a run of tool calls between two things the agent said, folded so the prose stays readable."),
};

export const Failed: Story = {
  args: {
    summary: "Ran 3 commands",
    failed: "1 failed",
    tail: <ToolRow verb="Ran" target="gh run watch 1189042" failed />,
    children: <ToolRow verb="Ran" target="gh run watch 1189042" failed />,
  },
  parameters: why("a fold where a call failed, so the count and the row read red before it is opened."),
};
