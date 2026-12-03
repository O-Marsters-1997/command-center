import type { Preview } from "storybook-solidjs-vite";
import "../app.css";
import { viewports } from "./viewports.ts";

const preview: Preview = {
  parameters: {
    viewport: { options: viewports },
    a11y: { test: "error", config: { rules: [{ id: "color-contrast", enabled: false }] } },
  },
  initialGlobals: { viewport: { value: "desktop", isRotated: false } },
};
export default preview;
