import type { Spend } from "@cc/wire/viewkit.ts";

/**
 * Spend as its share of the weekly window, with the API-equivalent dollars beside it.
 * @primitive SpendFigure
 */
export function SpendFigure(props: { spend: Spend; class?: string }) {
  const title = () =>
    props.spend.calibrating
      ? "Calibrating: not enough usage readings to know the weekly share yet"
      : props.spend.estimated
        ? "Estimated from your subscription plan until enough usage readings arrive"
        : "Share of this week's usage";
  return (
    <span data-component="spend-figure" class={["inline-flex items-baseline gap-1.5", props.class]} title={title()}>
      <span class="tabular-nums">{props.spend.pct}</span>
      <span class="text-micro font-normal text-meta tabular-nums">{props.spend.usd}</span>
    </span>
  );
}
