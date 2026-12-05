import type { JSX } from "@solidjs/web";
import { createSignal, For, Show } from "solid-js";
import { useNavigate } from "@solidjs/router";
import { DropdownMenu, type MenuItem } from "@cc/ui/dropdown-menu.tsx";
import { Dialog } from "@cc/ui/dialog.tsx";
import { EmptyState } from "@cc/ui/empty-state.tsx";
import { Icon } from "@cc/ui/icon.tsx";
import { Select } from "@cc/ui/select.tsx";
import { StatusDot } from "@cc/ui/status-dot.tsx";
import { Textarea } from "@cc/ui/textarea.tsx";
import { Button } from "@cc/ui/button.tsx";
import { detailsPanelId } from "../../components/layout/details-panel.tsx";
import { stampAgo } from "../../components/layout/rail-state.ts";
import { launchActions, launchFlight } from "../../lib/launch-styles.ts";
import { now } from "../../primitives/clock.ts";
import { postVerb } from "../../api/actions.ts";
import { draftFor, saveDraft } from "./session-log.ts";
import {
  btnPrimary,
  btnQuiet,
  btnSecondary,
  iconBtn,
  prose,
  raisedCard,
  toolMeta,
  toolRow,
  toolRule,
  toolTarget,
  toolVerb,
} from "./styles.ts";
import type { CallGroup, LogLine } from "@cc/wire/transcripts.ts";
import type { Confirm, NeedsCard, ResultCard, SessionPage } from "@cc/wire/view.ts";

const detailsMarker = "list-none [&::-webkit-details-marker]:hidden";
const diffRow: Record<string, string> = {
  add: "bg-add-soft shadow-[inset_2px_0_var(--color-add)]",
  del: "bg-del-soft shadow-[inset_2px_0_var(--color-del)]",
};

export function createVerbs(page: () => SessionPage) {
  const [confirming, setConfirming] = createSignal<{ verb: string; confirm: Confirm } | null>(null, {
    name: "verb-confirm",
  });
  const [fixing, setFixing] = createSignal(false, { name: "fix-ci-open" });
  const [error, setError] = createSignal("", { name: "verb-error" });
  const run = async (fields: Record<string, string>) => {
    try {
      await postVerb({ ticket: page().row.url, from: "session", ...fields });
      setError("");
    } catch (e) {
      setError((e as Error).message);
    }
  };
  const act = (verb: string) => {
    const confirm = page().actions.find((a) => a.verb === verb)?.confirm;
    if (confirm) setConfirming({ verb, confirm });
    else void run({ verb });
  };
  return { confirming, setConfirming, fixing, setFixing, error, run, act };
}

type Verbs = ReturnType<typeof createVerbs>;

function Spans(props: { spans: { text: string; code: boolean; strong?: boolean }[] }) {
  return (
    <For each={props.spans}>
      {(s) => (
        <Show
          when={s.code}
          fallback={
            <Show when={s.strong} fallback={s.text}>
              <strong>{s.text}</strong>
            </Show>
          }
        >
          <code class="rounded-xs bg-code-bg px-[0.3em] py-[0.05em] font-mono text-[0.92em] text-fg-2">{s.text}</code>
        </Show>
      )}
    </For>
  );
}

function ToolMeta(props: { line: LogLine }) {
  return (
    <span class={`${toolMeta} group-data-[glyph=failed]/tr:text-s-failed-ink`}>
      <Show when={!props.line.failed && (props.line.added || props.line.removed)} fallback={props.line.result}>
        <span class="text-add">+{props.line.added}</span> <span class="text-del">−{props.line.removed}</span>
      </Show>
    </span>
  );
}

function ToolRowHead(props: { line: LogLine }) {
  return (
    <>
      <Show when={props.line.failed}>
        <StatusDot word="failed" />
      </Show>
      <span class={`${toolVerb} group-data-[glyph=failed]/tr:text-s-failed-ink`}>{props.line.verb}</span>
      <code class={`${toolTarget} group-data-[glyph=failed]/tr:text-s-failed-ink`}>{props.line.arg}</code>
      <ToolMeta line={props.line} />
    </>
  );
}

function ToolRowStatic(props: { line: LogLine }) {
  return (
    <div class={`group/tr ${toolRow}`} data-glyph={props.line.failed ? "failed" : undefined}>
      <ToolRowHead line={props.line} />
    </div>
  );
}

export function LogLineView(props: { line: LogLine }) {
  return (
    <Show
      when={props.line.shape === "say"}
      fallback={
        <Show
          when={props.line.shape === "call"}
          fallback={
            <div class="line line-record">
              <div class={toolRow}>
                <span class={toolVerb}>{props.line.verb}</span>
                <span class={toolTarget}>
                  <Show when={props.line.href} fallback={props.line.arg}>
                    <a href={props.line.href} target="_blank" rel="noopener">
                      {props.line.arg}
                    </a>
                  </Show>
                </span>
                <span class={toolMeta}>{props.line.result}</span>
              </div>
              <Show when={props.line.checks.length}>
                <ul class={`${toolRule} m-0 list-none p-0`}>
                  <For each={props.line.checks}>
                    {(c) => (
                      <li class={toolRow} data-glyph={c.conclusion}>
                        <span class="min-w-0 flex-1 truncate">{c.name}</span>
                        <span class={toolMeta}>{c.elapsed}</span>
                        <Show when={c.details_url}>
                          <a href={c.details_url} target="_blank" rel="noopener">
                            output
                          </a>
                        </Show>
                      </li>
                    )}
                  </For>
                </ul>
              </Show>
            </div>
          }
        >
          <details class="line call group/tr" data-glyph={props.line.failed ? "failed" : undefined}>
            <summary class={`${toolRow} cursor-pointer rounded-sm hover:text-fg ${detailsMarker}`}>
              <ToolRowHead line={props.line} />
            </summary>
            <div class="mt-0.5 mb-2">
              <Show when={props.line.output}>
                <pre class="my-1 rounded-sm bg-code-bg px-3 py-2 font-mono text-xs whitespace-pre-wrap text-fg-2 group-data-[glyph=failed]/tr:text-s-failed-ink [overflow-wrap:anywhere]">
                  {props.line.output}
                </pre>
              </Show>
              <Show when={props.line.diff.length}>
                <div class="mt-1.5 overflow-hidden rounded-sm bg-raised font-mono text-xs leading-[1.7] shadow-[inset_0_0_0_1px_var(--color-border)]">
                  <For each={props.line.diff}>
                    {(d) => <div class={["px-3 whitespace-pre-wrap [overflow-wrap:anywhere]", diffRow[d.op]]}>{d.text}</div>}
                  </For>
                </div>
              </Show>
            </div>
          </details>
        </Show>
      }
    >
      <div class={`line line-say ${prose} [&_li::marker]:text-muted [&_p+p]:mt-[18px] [&_ul]:my-[18px] [&_ul]:list-disc [&_ul]:pl-5`}>
        <For each={props.line.blocks}>
          {(b) => (
            <Show
              when={b.list}
              fallback={
                <For each={b.items}>
                  {(item) => (
                    <p class="m-0">
                      <Spans spans={item} />
                    </p>
                  )}
                </For>
              }
            >
              <ul>
                <For each={b.items}>
                  {(item) => (
                    <li>
                      <Spans spans={item} />
                    </li>
                  )}
                </For>
              </ul>
            </Show>
          )}
        </For>
      </div>
    </Show>
  );
}

function ToolGroup(props: { group: CallGroup }) {
  return (
    <details class="group/tg -my-0.5">
      <summary class={`flex cursor-pointer flex-col ${detailsMarker}`}>
        <span class="-ml-0.5 inline-flex h-6 max-w-full items-center gap-1.5 self-start rounded-sm pr-1.5 pl-0.5 text-muted hover:bg-hover hover:text-fg">
          <Icon name="chev" class="size-3.5 transition-[rotate] duration-(--motion-base) ease-out group-open/tg:rotate-90" />
          <span class="truncate">{props.group.mix}</span>
          <Show when={props.group.failed}>
            <span class="text-s-failed-ink tabular-nums">· {props.group.failed} failed</span>
          </Show>
        </span>
        <span class={`${toolRule} block opacity-85 group-open/tg:hidden`}>
          <For each={props.group.lines.slice(-2)}>{(l) => <ToolRowStatic line={l} />}</For>
        </span>
      </summary>
      <div class={`${toolRule} py-0.5`}>
        <For each={props.group.lines}>{(l) => <LogLineView line={l} />}</For>
      </div>
    </details>
  );
}

function Bubble(props: { text: string; meta: string; queued?: boolean }) {
  return (
    <div class="my-1 flex flex-col items-end gap-1" data-queued={props.queued ? "" : undefined}>
      <div
        class={[
          "max-w-[min(82%,560px)] rounded-lg px-3.5 py-2.5 text-read leading-read",
          props.queued ? "text-fg-2 shadow-[inset_0_0_0_1px_var(--color-border)]" : "bg-bubble-bg",
        ]}
      >
        <p class="m-0 line-clamp-6 whitespace-pre-wrap [overflow-wrap:anywhere]" title={props.text}>
          {props.text}
        </p>
      </div>
      <span class="flex items-center gap-2 text-sm text-meta">
        <Show when={props.queued}>
          <StatusDot word="pending" />
        </Show>
        {props.meta}
      </span>
    </div>
  );
}

function RunMark(props: { label: string }) {
  return (
    <div class="flex items-center gap-2.5 text-sm font-medium text-meta after:h-px after:flex-1 after:bg-border-soft after:content-['']">
      {props.label}
    </div>
  );
}

function ResultCardView(props: { label: string; final: LogLine | null; result: ResultCard | null }) {
  return (
    <section class={`${raisedCard} flex flex-col gap-2.5 px-4 py-3.5`} aria-label="Run result">
      <div class="flex items-center gap-2.5">
        <span class="font-semibold">{props.label}</span>
        <Show when={props.result}>
          {(r) => <span class="ml-auto text-sm tabular-nums text-meta max-phone:hidden">{r().summary}</span>}
        </Show>
      </div>
      <Show when={props.final}>
        {(line) => (
          <div class="[&_.line-say]:text-md [&_.line-say]:leading-[1.6] [&_.line-say]:text-fg-2">
            <LogLineView line={line()} />
          </div>
        )}
      </Show>
      <Show when={props.result?.prurl}>
        <div class="flex items-center gap-3 border-t border-border-soft pt-2.5">
          <a
            class="inline-flex h-[22px] items-center gap-1 rounded-sm bg-raised px-[7px] text-sm tabular-nums text-fg-2 no-underline shadow-[inset_0_0_0_1px_var(--color-border)] hover:text-fg hover:shadow-[inset_0_0_0_1px_var(--color-border-strong)]"
            href={props.result?.prurl}
            target="_blank"
            rel="noopener"
          >
            <Icon name="pr" class="size-[13px]" />
            {props.result?.pr_label || "PR"}
          </a>
        </div>
      </Show>
    </section>
  );
}

export function ReaderTranscript(props: { page: SessionPage; live: (path: string) => JSX.Element }) {
  const stream = () =>
    props.page.turns
      .slice()
      .reverse()
      .find((t) => t.log.stream_path)?.log.stream_path ?? "";
  return (
    <div class="flex flex-col gap-[18px]">
      <Show when={props.page.prompt.kept}>
        <Bubble text={props.page.prompt.text} meta="You" />
      </Show>
      <Show when={props.page.empty}>
        <EmptyState>Nothing to show yet: no run has written a log.</EmptyState>
      </Show>
      <For each={props.page.turns}>
        {(turn) => (
          <>
            <Show when={turn.you}>
              <Bubble text={turn.you} meta="You" />
            </Show>
            <Show when={turn.run}>
              <RunMark label={turn.run} />
            </Show>
            <For each={turn.log.phases}>
              {(phase) => (
                <div class="flex flex-col [&>.line-say:first-child]:mt-0 [&>.line-say:last-child]:mb-0 [&>.line-say]:my-[9px]">
                <For each={phase.items}>
                  {(item) => (
                    <Show
                      when={item.folded}
                      fallback={
                        <Show when={!item.first_fail}>
                          <LogLineView line={item.line} />
                        </Show>
                      }
                    >
                      <ToolGroup group={item.group} />
                    </Show>
                  )}
                </For>
                </div>
              )}
            </For>
            <Show when={turn.log.final || turn.result}>
              <ResultCardView label={turn.run || "Result"} final={turn.log.final} result={turn.result} />
            </Show>
            <Show when={turn.ask}>
              <p class={`m-0 ${prose}`}>{turn.ask}</p>
            </Show>
          </>
        )}
      </For>
      <Show when={stream()} keyed>
        {(path) => props.live(path)}
      </Show>
      <For each={props.page.pending_messages}>{(m) => <Bubble text={m} meta="Queued for when this run ends" queued />}</For>
    </div>
  );
}

export function SessionHeader(props: { page: SessionPage; verbs: Verbs }) {
  const navigate = useNavigate();
  const row = () => props.page.row;
  const items = (): MenuItem[] => [
    ...props.page.actions.map((a) => ({
      label: a.label,
      group: a.section,
      disabled: !a.available || a.pending,
      hint: a.pending ? "Queued" : a.available ? "" : a.why,
      onSelect: () => props.verbs.act(a.verb),
    })),
    ...(props.page.fix_ci ? [{ label: "Fix CI", group: "more", onSelect: () => props.verbs.setFixing(true) }] : []),
    ...(props.page.prurl
      ? [{ label: "Open PR", group: "more", onSelect: () => window.open(props.page.prurl, "_blank", "noopener") }]
      : []),
    ...(props.page.raw || props.page.insights_on
      ? [{ label: "Transcript", group: "views", onSelect: () => navigate(props.page.transcript_path) }]
      : []),
    { label: "Raw log", group: "views", onSelect: () => navigate(props.page.raw_path) },
    { label: "Insights", group: "views", onSelect: () => navigate(props.page.insights_path) },
  ];
  return (
    <header class="sticky top-0 z-10 flex min-h-(--bar-h) items-center gap-1.5 bg-canvas py-2 pr-3 pl-8 max-phone:gap-0.5 max-phone:py-1.5 max-phone:pr-1.5 max-phone:pl-1">
      <a class={`${iconBtn} min-phone:hidden`} href="/" aria-label="Back to sessions">
        <Icon name="back" />
      </a>
      <div class="min-w-0 flex-1">
        <div class="flex min-w-0 items-center gap-3 max-phone:gap-2">
          <h1 class="m-0 truncate text-title font-semibold tracking-[-0.012em] max-phone:text-md">
            {row().title || props.page.ref}
          </h1>
          <StatusDot word={row().glyph} pulse={row().alive}>
            <span class="max-phone:text-sm">{row().label}</span>
          </StatusDot>
        </div>
        <div class="mt-px flex min-w-0 gap-1.5 overflow-hidden font-mono text-xs whitespace-nowrap text-meta max-phone:hidden [&>span]:flex-none [&>span+span]:before:mr-1.5 [&>span+span]:before:text-border-strong [&>span+span]:before:content-['/']">
          <span>
            {row().repo} {props.page.ref}
          </span>
          <Show when={row().branch}>
            <span>{row().branch}</span>
          </Show>
          <Show when={row().worktree}>
            <span class="min-w-0 shrink! truncate" title={row().worktree}>
              {row().worktree}
            </span>
          </Show>
          <Show when={props.page.launched}>
            {(at) => (
              <span class="flex-none font-sans before:content-['·']!">Launched {stampAgo(at().stamp, now())}</span>
            )}
          </Show>
        </div>
      </div>
      <a
        class={`${btnQuiet} mr-0.5 max-phone:px-2`}
        href={props.page.review ? props.page.transcript_path : props.page.changes_path}
        data-key="d"
        title="Open the review  D"
        aria-current={props.page.review ? "page" : undefined}
      >
        <Icon name="diff" />
        <span class="max-phone:hidden">Review</span>
      </a>
      <button type="button" class={iconBtn} popovertarget={detailsPanelId} aria-label="Details" title="Details  \">
        <Icon name="panel" />
      </button>
      <DropdownMenu label="Session actions" icon="more" triggerClass={iconBtn} items={items()} />
      <div class="sr-only" aria-hidden="true">
        <For each={props.page.actions.filter((a) => a.key)}>
          {(a) => (
            <button
              type="button"
              tabindex="-1"
              data-key={a.key}
              disabled={a.pending || !a.available}
              onClick={() => props.verbs.act(a.verb)}
            />
          )}
        </For>
        <Show when={props.page.fix_ci}>
          <button type="button" tabindex="-1" data-key="i" onClick={() => props.verbs.setFixing(true)} />
        </Show>
        <Show when={props.page.prurl}>
          <a tabindex="-1" href={props.page.prurl} data-key="o" target="_blank" rel="noopener" />
        </Show>
      </div>
    </header>
  );
}

const cardTone: Record<string, string> = {
  attention:
    "bg-[color-mix(in_oklab,var(--color-accent),var(--color-raised)_95%)] shadow-[0_0_0_1px_var(--color-accent-line),0_8px_24px_-12px_oklch(0.2_0.01_90/0.18)] [&_[data-card=head]]:text-accent-ink",
  failed:
    "bg-[color-mix(in_oklab,var(--color-s-failed),var(--color-raised)_95%)] shadow-[0_0_0_1px_var(--color-s-failed-line),0_8px_24px_-12px_oklch(0.2_0.01_90/0.18)] [&_[data-card=head]]:text-s-failed-ink",
  quiet: "bg-raised shadow-raised [&_[data-card=head]]:text-fg-2",
};

function NeedsCardView(props: { card: NeedsCard; glyph: SessionPage["row"]["glyph"]; onAction: (verb: string) => void }) {
  return (
    <section class={["flex flex-col gap-1.5 rounded-lg px-4 pt-3.5 pb-4", cardTone[props.card.tone]]} aria-label={props.card.word}>
      <StatusDot word={props.glyph}>
        <span class="text-sm font-semibold" data-card="head">
          {props.card.word}
        </span>
      </StatusDot>
      <h2 class="m-0 text-title font-semibold tracking-[-0.01em] text-balance text-fg">{props.card.title}</h2>
      <Show when={props.card.why}>
        <p class="m-0 max-w-[62ch] text-[13.5px] leading-[1.55] text-pretty text-fg-2">{props.card.why}</p>
      </Show>
      <div class="mt-2 flex flex-wrap gap-2 max-phone:flex-col max-phone:items-stretch">
        <For each={props.card.actions}>
          {(a) => (
            <button
              class={[a.primary ? btnPrimary : btnSecondary, "max-phone:h-11 max-phone:text-md"]}
              type="button"
              onClick={() => props.onAction(a.verb)}
            >
              {a.label}
            </button>
          )}
        </For>
      </div>
    </section>
  );
}

function Composer(props: { page: SessionPage }) {
  const ticket = () => props.page.row.url;
  const [text, setText] = createSignal(() => draftFor(ticket()), { name: "composer-text" });
  const [model, setModel] = createSignal(() => props.page.model, { name: "composer-model" });
  const [effort, setEffort] = createSignal("", { name: "composer-effort" });
  const [error, setError] = createSignal("", { name: "composer-error" });

  const send = async () => {
    const prompt = text().trim();
    if (!prompt) return;
    try {
      await postVerb({ ticket: ticket(), from: "session", verb: "follow-up", prompt, model: model(), effort: effort() });
      setText("");
      saveDraft(ticket(), "");
      setError("");
    } catch (e) {
      setError((e as Error).message);
    }
  };

  return (
    <form
      class={`${raisedCard} flex flex-col focus-within:shadow-[0_0_0_1px_var(--color-border-strong),0_8px_24px_-10px_oklch(0.2_0.01_90/0.18)]`}
      onSubmit={(e) => {
        e.preventDefault();
        void send();
      }}
    >
      <textarea
        class="block min-h-[46px] w-full resize-none border-0 bg-transparent px-3.5 pt-3 pb-1.5 text-read leading-normal text-fg placeholder:text-meta focus-visible:outline-none"
        rows={1}
        data-key="enter"
        value={text()}
        placeholder={props.page.agent_running ? "Queue a follow-up for when this run ends" : "Reply or add a follow-up"}
        aria-label={props.page.awaiting_input ? "reply" : "follow-up prompt"}
        onInput={(e) => {
          setText(e.currentTarget.value);
          saveDraft(ticket(), e.currentTarget.value);
        }}
      />
      <div class="flex items-center gap-1 px-2 pt-1.5 pb-2">
        <Select
          variant="chip"
          label="Model"
          value={model()}
          onChange={setModel}
          options={props.page.models.map((m) => ({ value: m, label: m }))}
        />
        <Select
          variant="chip"
          label="Effort"
          value={effort()}
          onChange={setEffort}
          options={[{ value: "", label: "Default effort" }, ...props.page.efforts.map((f) => ({ value: f, label: `${f} effort` }))]}
        />
        <button
          class="ml-auto inline-grid size-[30px] flex-none cursor-pointer place-items-center rounded-sm border-0 bg-accent text-accent-on hover:bg-accent-hover focus-visible:shadow-focus disabled:cursor-default disabled:bg-hover disabled:text-meta max-phone:size-9"
          type="submit"
          aria-label={props.page.awaiting_input ? "Reply" : "Send"}
          disabled={text().trim() === ""}
        >
          <Icon name="send" />
        </button>
      </div>
      <Show when={error()}>
        <p class="m-0 px-3.5 pb-2 text-sm text-s-failed-ink" role="alert">
          {error()}
        </p>
      </Show>
    </form>
  );
}

export function Dock(props: { page: SessionPage; verbs: Verbs }) {
  return (
    <div class="sticky bottom-0 z-10 mx-auto flex w-full max-w-(--col-w) flex-col gap-2 bg-canvas px-8 pt-2 pb-4 max-phone:px-2.5 max-phone:pb-[calc(10px+env(safe-area-inset-bottom))]">
      <Show when={props.page.card}>
        {(card) => <NeedsCardView card={card()} glyph={props.page.row.glyph} onAction={props.verbs.act} />}
      </Show>
      <For each={props.page.actions.filter((a) => a.pending)}>
        {(a) => (
          <p class="m-0 flex items-center gap-2 text-sm text-muted" data-pending-verb={a.verb}>
            <StatusDot word="pending" />
            {a.label} queued: the loop acts on its next tick.
          </p>
        )}
      </For>
      <Show when={props.verbs.error()}>
        <p class="m-0 text-sm text-s-failed-ink" role="alert">
          {props.verbs.error()}
        </p>
      </Show>
      <Show when={props.page.follow_up}>
        <Composer page={props.page} />
      </Show>
    </div>
  );
}

export function VerbDialogs(props: { page: SessionPage; verbs: Verbs }) {
  const [fixPrompt, setFixPrompt] = createSignal(() => props.page.fix_ci_prompt, { name: "fix-ci-prompt" });
  return (
    <>
      <Dialog open={props.verbs.confirming() !== null} title={props.verbs.confirming()?.confirm.title ?? "Confirm"} onClose={() => props.verbs.setConfirming(null)}>
        <p>{props.verbs.confirming()?.confirm.body}</p>
        <dl>
          <For each={props.verbs.confirming()?.confirm.risk ?? []}>
            {(r) => (
              <div class="flex gap-2">
                <dt class="text-muted">{r.label}</dt>
                <dd class="font-mono">{r.value}</dd>
              </div>
            )}
          </For>
        </dl>
        <div class={launchActions}>
          <Button variant="ghost" onClick={() => props.verbs.setConfirming(null)}>
            Cancel
          </Button>
          <Button
            variant="danger"
            onClick={() => {
              const c = props.verbs.confirming();
              props.verbs.setConfirming(null);
              if (c) void props.verbs.run({ verb: c.verb });
            }}
          >
            {props.verbs.confirming()?.confirm.action ?? "Confirm"}
          </Button>
        </div>
      </Dialog>
      <Dialog open={props.verbs.fixing()} title="Fix CI" onClose={() => props.verbs.setFixing(false)}>
        <p class="text-sm text-muted">The failed log of each red Actions check is attached when you send.</p>
        <ul class={launchFlight}>
          <For each={props.page.row.red_checks}>
            {(c) => (
              <li>
                <Show when={c.DetailsURL} fallback={c.Name}>
                  <a href={c.DetailsURL} target="_blank" rel="noopener">
                    {c.Name}
                  </a>
                </Show>
              </li>
            )}
          </For>
        </ul>
        <Textarea rows={6} required aria-label="Prompt" value={fixPrompt()} onInput={(e) => setFixPrompt(e.currentTarget.value)} />
        <div class={launchActions}>
          <Button variant="ghost" onClick={() => props.verbs.setFixing(false)}>
            Cancel
          </Button>
          <Button
            variant="primary"
            onClick={() => {
              props.verbs.setFixing(false);
              void props.verbs.run({ verb: "follow-up", prompt: fixPrompt(), model: props.page.model });
            }}
          >
            Send
          </Button>
        </div>
      </Dialog>
    </>
  );
}
