import { Select as Primitive } from "@kobalte/core/select";
import { createSignal, Show } from "solid-js";
import { tv } from "tailwind-variants";
import { Icon } from "./icon.tsx";

export type SelectOption = { value: string; label: string };

type Choice = { key: string; label: string };

const noValue = "\u0000none";

export const select = tv({
  slots: {
    trigger:
      "inline-flex cursor-pointer items-center justify-between whitespace-nowrap focus-visible:shadow-focus",
    icon: "size-3",
    content: "z-50 max-h-72 overflow-auto rounded-sm border border-border bg-surface p-1 shadow-overlay",
    item: "flex min-h-7 cursor-pointer items-center rounded-sm px-2 outline-none focus-visible:shadow-none data-highlighted:bg-surface-2 data-selected:font-medium",
  },
  variants: {
    variant: {
      field: {
        trigger: "min-h-[30px] gap-1.5 rounded-sm border border-border bg-surface px-2 text-xs text-fg",
        item: "text-xs",
      },
      bare: { trigger: "h-full gap-1.5 border-0 bg-transparent p-0 text-[inherit] [font:inherit]", item: "text-xs" },
      chip: {
        content: "min-w-[200px] max-w-[360px] border-0 border-fg bg-overlay",
        item: "min-h-8 gap-2.5 rounded-[4px] px-2 text-ui text-fg data-selected:font-normal",
        trigger:
          "flex h-[26px] gap-[3px] rounded-sm border-0 bg-transparent pr-1.5 pl-2 text-sm text-muted transition-[background-color,color] duration-(--motion-fast) ease-(--ease-out) hover:bg-hover hover:text-fg data-expanded:bg-hover data-expanded:text-fg",
      },
    },
  },
  defaultVariants: { variant: "field" },
});

export type SelectProps = {
  /** Names the control for assistive technology; there is no visible label. */
  label: string;
  options: SelectOption[];
  /** Submits the selected value with the enclosing form under this name. */
  name?: string;
  /** The value the server holds; the control follows it, and follows the operator between changes. */
  value?: string;
  variant?: "field" | "bare" | "chip";
  /** Heads the open menu, chip variant only. */
  title?: string;
  /** Follows the chosen label on the trigger, never in the menu. */
  valueSuffix?: string;
  class?: string;
  onChange?: (value: string) => void;
};

/**
 * A single-choice dropdown that posts its value with a form like a native select.
 * @primitive Select
 */
export function Select(props: SelectProps) {
  let field: HTMLInputElement | undefined;
  let trigger: HTMLButtonElement | undefined;
  const slots = () => select({ variant: props.variant });
  const [current, setCurrent] = createSignal(() => props.value, { name: "select.value" });
  const choices = (): Choice[] => props.options.map((o) => ({ key: o.value || noValue, label: o.label }));
  const chosen = (): Choice =>
    choices().find((c) => c.key === (current() || noValue)) ?? choices()[0] ?? { key: noValue, label: "" };
  const posted = () => (chosen().key === noValue ? "" : chosen().key);
  return (
    <Primitive<Choice>
      data-component="select"
      options={choices()}
      optionValue="key"
      optionTextValue="label"
      multiple={false}
      placement={props.variant === "chip" ? "top-start" : "bottom"}
      gutter={props.variant === "chip" ? 6 : 8}
      value={chosen()}
      disallowEmptySelection
      onChange={(choice) => {
        if (!choice) return;
        const value = choice.key === noValue ? "" : choice.key;
        if (value === posted()) return;
        setCurrent(value);
        queueMicrotask(() => field?.dispatchEvent(new Event("change", { bubbles: true })));
        props.onChange?.(value);
      }}
      itemComponent={(item) => (
        <Primitive.Item item={item.item} class={slots().item()}>
          <Primitive.ItemLabel>{item.item.rawValue.label}</Primitive.ItemLabel>
          <Show when={props.variant === "chip"}>
            <Primitive.ItemIndicator>
              <Icon name="check" class="size-3.5 text-fg-2" />
            </Primitive.ItemIndicator>
          </Show>
        </Primitive.Item>
      )}
    >
      <Show when={props.name}>
        {(name) => <input ref={field} type="hidden" name={name()} value={posted()} />}
      </Show>
      <Primitive.Trigger
        ref={trigger}
        data-component={props.variant === "chip" ? "chip" : undefined}
        aria-label={props.label}
        class={slots().trigger({ class: props.class })}
      >
        <Primitive.Value<Choice>>{(state) => `${state.selectedOption()?.label ?? ""}${props.valueSuffix ?? ""}`}</Primitive.Value>
        <Primitive.Icon>
          <Icon name="down" class={slots().icon()} />
        </Primitive.Icon>
      </Primitive.Trigger>
      <Primitive.Portal mount={trigger?.closest("dialog") ?? document.body}>
        <Primitive.Content data-part="panel" class={slots().content()}>
          <Show when={props.title}>
            <div class="px-2 pt-1.5 pb-1 text-[12px] text-meta">{props.title}</div>
          </Show>
          <Primitive.Listbox />
        </Primitive.Content>
      </Primitive.Portal>
    </Primitive>
  );
}
