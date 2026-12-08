import type { Choice } from "../../packages/wire/src/view.ts";

export const choiceOf = (label: string): Choice => ({ value: label.toLowerCase().replaceAll(" ", "-"), label });

export const modelChoices = (labels: string[]): Choice[] => labels.map(choiceOf);

export const effortChoices = (labels: string[]): Choice[] => [{ value: "", label: "Default" }, ...labels.map(choiceOf)];
