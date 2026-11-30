import { Tabs } from "./tabs.tsx";

export default { title: "Tabs", component: Tabs };

export const Request = () => (
  <Tabs
    label="Request view"
    tabs={[
      { id: "prompt", label: "Prompt", panel: <p>The prompt sent to the agent.</p> },
      { id: "comments", label: "Comments", panel: <p>Pending review comments.</p> },
      { id: "files", label: "Files", panel: <p>Changed files.</p> },
    ]}
  />
);
