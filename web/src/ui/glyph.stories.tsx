import { For } from "solid-js";
import { Glyph } from "./glyph.tsx";

export default { title: "Glyph", component: Glyph };

const words = ["blocked", "ready", "running", "pending", "checking", "attention", "done", "failed"];

export const AllWords = () => (
  <div class="flex flex-wrap gap-4">
    <For each={words}>{(word) => <Glyph word={word}>{word}</Glyph>}</For>
  </div>
);

export const Titled = () => <Glyph word="ready" title="Ready to launch" />;

export const Pulsing = () => (
  <Glyph word="running" pulse title="Running">
    running
  </Glyph>
);
