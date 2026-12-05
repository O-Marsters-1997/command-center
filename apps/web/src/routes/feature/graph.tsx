import { createMemo, createProjection, createSignal, For, onSettled, Show } from "solid-js";
import { cardTag, subline, waveSubtitle } from "./graph-card.ts";
import { button } from "@cc/ui/button.tsx";
import { StatusDot } from "@cc/ui/status-dot.tsx";
import {
  CARD,
  MARGIN,
  bounds as layoutBounds,
  edgePath,
  edgesFor,
  layoutWaves,
  traceChain,
  waveLabel,
} from "./layout.ts";
import type { Group, Row } from "@cc/wire/view.ts";

const PHONE = "(max-width: 639px)";
const DIRECTIONS: Record<string, [number, number]> = {
  ArrowUp: [0, -1],
  ArrowDown: [0, 1],
  ArrowLeft: [-1, 0],
  ArrowRight: [1, 0],
};

type Node = Row & { col: number; x: number; y: number };

function rowsOf(groups: Group[]): Row[] {
  return groups.flatMap((g) => (g.root ? [g.root, ...g.children] : g.children));
}

export function FeatureGraph(props: { groups: Group[] }) {
  const nodes = createProjection<Node[]>(() => layoutWaves(rowsOf(props.groups), CARD), [], { key: "url" });
  const edges = createMemo(() => edgesFor(nodes, (n) => n.blocking));
  const size = createMemo(() => layoutBounds(nodes, CARD));
  const cols = createMemo(() => {
    const waves = nodes.reduce((m, n) => Math.max(m, n.col + 1), 0);
    return Array.from({ length: waves }, (_, col) => col);
  });
  const inCol = (col: number) => nodes.filter((n) => n.col === col);

  const [focused, setFocused] = createSignal<string | null>(null);
  const [hovered, setHovered] = createSignal<string | null>(null);
  const [phone, setPhone] = createSignal(typeof matchMedia === "function" && matchMedia(PHONE).matches);

  onSettled(() => {
    if (typeof matchMedia !== "function") return;
    const query = matchMedia(PHONE);
    const onChange = (e: MediaQueryListEvent) => {
      setHovered(null);
      setFocused(null);
      setPhone(e.matches);
    };
    query.addEventListener("change", onChange);
    return () => query.removeEventListener("change", onChange);
  });

  const traced = createMemo(() => {
    const from = hovered() ?? focused();
    return from ? traceChain(from, edges()) : new Set<string>();
  });

  const [selected, setSelected] = createSignal<string | null>(null, { name: "graph-selected" });
  const panelNode = createMemo(() => nodes.find((n) => n.url === selected()), { name: "graph-panel-node" });

  function focusNode(from: HTMLElement, url: string) {
    const cards = from.closest("[data-graph]")?.querySelectorAll<HTMLElement>("[data-node]");
    [...(cards ?? [])].find((el) => el.dataset.url === url)?.focus();
  }

  function onNodeKeyDown(e: KeyboardEvent, node: Node) {
    if (!(e.currentTarget instanceof HTMLElement) || e.ctrlKey || e.metaKey || e.altKey) return;
    if (e.key === "Enter") {
      e.preventDefault();
      setSelected(node.url);
      return;
    }
    if (e.key === "Escape" && selected() !== null) {
      e.preventDefault();
      setSelected(null);
      return;
    }
    const step = e.key.toLowerCase() === "j" ? 1 : e.key.toLowerCase() === "k" ? -1 : 0;
    if (step !== 0) {
      e.preventDefault();
      e.stopPropagation();
      const next = nodes[nodes.findIndex((n) => n.url === node.url) + step];
      if (next) focusNode(e.currentTarget, next.url);
      return;
    }
    const dir = DIRECTIONS[e.key];
    if (!dir) return;
    e.preventDefault();
    const [dCol] = dir;
    const inDirection =
      dCol === 0
        ? nodes.filter((n) => n.col === node.col && n.url !== node.url)
        : nodes.filter((n) => Math.sign(n.col - node.col) === dCol);
    const nearest = [...inDirection].sort((a, b) => Math.abs(a.y - node.y) - Math.abs(b.y - node.y))[0];
    if (nearest) focusNode(e.currentTarget, nearest.url);
  }

  const card = (node: Node, stacked: boolean) => {
    const lit = () => traced().has(node.url);
    return (
      <a
        data-node
        data-url={node.url}
        class={[
          "grid cursor-pointer content-start gap-1 rounded-lg border px-3 py-2 text-left no-underline [font:inherit] text-inherit",
          stacked ? "w-full" : "absolute",
          node.glyph === "blocked" ? "bg-canvas border-dashed" : "bg-surface",
          lit() ? "border-s-attention" : selected() === node.url ? "border-accent" : node.glyph === "done" ? "border-border-soft" : "border-border",
        ]}
        style={
          stacked
            ? { height: `${CARD.nodeH}px` }
            : { left: `${node.x}px`, top: `${node.y}px`, width: `${CARD.nodeW}px`, height: `${CARD.nodeH}px` }
        }
        href={node.session_path || undefined}
        onPointerEnter={(e) => {
          if (e.pointerType === "mouse") setHovered(node.url);
        }}
        onPointerLeave={() => setHovered(null)}
        onFocus={(e) => {
          if (e.currentTarget.matches(":focus-visible")) setFocused(node.url);
        }}
        onBlur={() => setFocused(null)}
        onKeyDown={(e) => onNodeKeyDown(e, node)}
      >
        <span class="flex items-center gap-2">
          <StatusDot word={node.glyph} pulse={node.alive} title={node.label} />
          <span class="font-mono text-xs text-meta">{node.ref}</span>
          <span class="ml-auto truncate text-xs text-muted">{cardTag(node)}</span>
        </span>
        <span class="line-clamp-2 overflow-hidden text-sm font-medium leading-[1.35]">
          {node.title || "untitled"}
        </span>
        <span class="overflow-hidden text-ellipsis whitespace-nowrap text-xs text-muted">{subline(node)}</span>
      </a>
    );
  };

  return (
    <Show when={nodes.length > 0} fallback={<p class="px-2 py-3 text-sm text-muted">No tickets match this view.</p>}>
      <div data-graph class="flex items-start gap-3">
        <Show
          when={!phone()}
          fallback={
            <div class="grid gap-4">
              <For each={cols()}>
                {(col) => (
                  <section class="grid gap-2">
                    <h3 class="text-xs text-muted">
                      <b class="font-medium text-fg-2">{waveLabel(col)}</b> {waveSubtitle(col, inCol(col))}
                    </h3>
                    <For each={inCol(col)}>{(node) => card(node, true)}</For>
                  </section>
                )}
              </For>
            </div>
          }
        >
          <div class="relative h-[70vh] min-w-0 flex-1 overflow-auto rounded border border-border" data-graph-panel>
            <div class="relative" style={{ width: `${size().width}px`, height: `${size().height}px` }}>
              <For each={cols()}>
                {(col) => (
                  <span
                    class="absolute top-1 w-60 truncate text-xs text-muted"
                    style={{ left: `${MARGIN + col * CARD.colW}px` }}
                  >
                    <b class="font-medium text-fg-2">{waveLabel(col)}</b> {waveSubtitle(col, inCol(col))}
                  </span>
                )}
              </For>
              <svg width={size().width} height={size().height} aria-hidden="true">
                <For each={edges()} keyed={(edge) => `${edge.from.url}>${edge.to.url}`}>
                  {(edge) => {
                    const lit = () => traced().has(edge().from.url) && traced().has(edge().to.url);
                    return (
                      <path
                        class={["fill-none", lit() ? "stroke-s-attention stroke-[2.5]" : "stroke-border stroke-[1.5]"]}
                        stroke-dasharray={edge().from.glyph === "done" ? undefined : "5 4"}
                        d={edgePath(edge(), CARD)}
                      />
                    );
                  }}
                </For>
              </svg>
              <For each={nodes}>{(node) => card(node, false)}</For>
            </div>
          </div>
        </Show>
        <Show when={!phone() && panelNode()}>
          {(node) => (
            <aside
              class="grid w-[400px] flex-none content-start gap-2 rounded border border-border bg-surface p-4"
              aria-label="ticket"
            >
              <div class="flex items-center gap-2">
                <StatusDot word={node().glyph} pulse={node().alive} title={node().label} />
                <span class="font-mono text-xs text-meta">{node().ref}</span>
                <button
                  type="button"
                  class={button({ variant: "ghost", small: true, class: "ml-auto" })}
                  onClick={() => setSelected(null)}
                >
                  Close
                </button>
              </div>
              <h3 class="text-md font-semibold">{node().title || "untitled"}</h3>
              <p class="text-sm text-fg-2">{node().label}</p>
              <p class="text-sm text-muted">{subline(node())}</p>
              <Show when={node().session_path}>
                <a
                  class={button({ variant: "primary", small: true, class: "justify-self-start" })}
                  href={node().session_path}
                >
                  Open session
                </a>
              </Show>
            </aside>
          )}
        </Show>
      </div>
    </Show>
  );
}
