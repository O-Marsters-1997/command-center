import { For } from "solid-js";
import { Dynamic } from "@solidjs/web";

type Story = () => unknown;
type Module = { default: { title: string }; [name: string]: unknown };

const modules = import.meta.glob<Module>("./ui/*.stories.tsx", { eager: true });

const stories = Object.values(modules).flatMap((mod) =>
  Object.entries(mod)
    .filter(([name]) => name !== "default")
    .map(([name, story]) => ({
      id: `${mod.default.title}-${name}`,
      title: mod.default.title,
      name,
      story: story as Story,
    })),
);

const widths = [1440, 390];

export default function Catalogue() {
  return (
    <section data-route="catalogue" class="grid gap-8 p-4">
      <For each={stories}>
        {(entry) => (
          <article id={entry.id}>
            <h2 class="mb-2 text-sm font-medium">
              {entry.title} / {entry.name}
            </h2>
            <div class="flex flex-wrap items-start gap-4">
              <For each={widths}>
                {(width) => (
                  <div
                    data-width={width}
                    class="overflow-auto border border-dashed p-4"
                    style={{ width: `${width}px`, "max-width": "100%" }}
                  >
                    <Dynamic component={entry.story as () => never} />
                  </div>
                )}
              </For>
            </div>
          </article>
        )}
      </For>
    </section>
  );
}
