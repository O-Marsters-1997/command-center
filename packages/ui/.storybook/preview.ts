import type { Preview } from "storybook-solidjs-vite";
import "../app.css";
import { viewports } from "./viewports.ts";

const preview: Preview = {
  parameters: {
    viewport: { options: viewports },
    a11y: { test: "error", config: { rules: [{ id: "color-contrast", enabled: false }] } },
  },
  afterEach: ({ canvasElement, title }) => {
    const root = canvasElement.firstElementChild;
    const marked = (el: Element) => el.hasAttribute("data-component");
    if (!root || !(marked(root) || (root.children.length > 0 && Array.from(root.children).every(marked)))) {
      throw new Error(`${title}: the story's root has no data-component, nor do all of a wrapper's children`);
    }
  },
  initialGlobals: { viewport: { value: "desktop", isRotated: false } },
};
export default preview;
