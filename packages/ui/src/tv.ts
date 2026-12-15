import { createTV } from "tailwind-variants/config";
import { mergeTheme } from "./merge-theme";

export const tv = createTV({ twMergeConfig: { extend: { theme: mergeTheme } } });
export type { VariantProps } from "tailwind-variants";
