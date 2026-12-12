import { createEffect, onCleanup } from "solid-js";
import type { ChartHostCommonOptions, ChartRendererHostOptions } from "@tanstack/charts";
import { createChartRendererAdapter } from "@tanstack/charts/adapter/renderer";
import { createSvgChartRenderer } from "@tanstack/charts/svg/renderer";

type Options = ChartRendererHostOptions<any>;

export type ChartProps = {
  definition: object;
  label: string;
  aspectRatio?: number;
  height?: number;
  onSelect?: ChartHostCommonOptions<any>["onSelect"];
};

const renderer = createSvgChartRenderer();

/**
 * Renders a TanStack chart definition as SVG, redrawn when the definition changes.
 * @primitive Chart
 */
export function Chart(props: ChartProps) {
  let host!: HTMLDivElement;
  const options = (): Options => ({
    definition: props.definition as Options["definition"],
    ariaLabel: props.label,
    renderer,
    ...(props.height === undefined ? {} : { height: props.height }),
    ...(props.aspectRatio === undefined ? {} : { aspectRatio: props.aspectRatio }),
    ...(props.onSelect === undefined ? {} : { onSelect: props.onSelect }),
  });
  let adapter: ReturnType<typeof createChartRendererAdapter<any>> | undefined;

  createEffect(options, (next) => {
    const frame = requestAnimationFrame(() => {
      if (adapter) {
        adapter.update(next);
        return;
      }
      adapter = createChartRendererAdapter(next);
      adapter.mount(host);
    });
    return () => cancelAnimationFrame(frame);
  });
  onCleanup(() => adapter?.destroy());

  return (
    <div
      ref={host}
      data-component="chart"
      class="ts-chart-host w-full"
      style={
        props.height === undefined
          ? { "aspect-ratio": String(props.aspectRatio ?? 3) }
          : { height: `${props.height}px` }
      }
    />
  );
}
