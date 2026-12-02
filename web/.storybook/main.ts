import type { StorybookConfig } from "storybook-solidjs-vite";

const config: StorybookConfig = {
  framework: "storybook-solidjs-vite",
  stories: ["../src/ui/*.stories.tsx"],
  addons: ["@storybook/addon-docs", "@storybook/addon-a11y", "@storybook/addon-vitest"],
  viteFinal: (viteConfig) =>
    process.env.VITEST
      ? {
          ...viteConfig,
          plugins: viteConfig.plugins?.filter((p) => !(p && "name" in p && p.name === "solid")),
        }
      : viteConfig,
};
export default config;
