import type { Preview } from "storybook-solidjs-vite";
import "../app.css";
import { viewports } from "./viewports.ts";

const preview: Preview = {
  parameters: {
    viewport: { options: viewports },
    a11y: { test: "error", config: { rules: [{ id: "color-contrast", enabled: false }] } },
  },
  afterEach: ({ canvasElement, title }) => {
    if (!canvasElement.querySelector("[data-component]")) {
      throw new Error(`${title}: the story renders no element with data-component`);
    }
  },
  initialGlobals: { viewport: { value: "desktop", isRotated: false } },
};
export default preview;
