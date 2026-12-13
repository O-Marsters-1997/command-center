import type { JSX } from "@solidjs/web";
import { createSignal, For, Show } from "solid-js";
import { useNavigate } from "@solidjs/router";
import { Bubble } from "@cc/ui/bubble.tsx";
import { Button, button } from "@cc/ui/button.tsx";
import { Dialog } from "@cc/ui/dialog.tsx";
import { DropdownMenu, type MenuItem } from "@cc/ui/dropdown-menu.tsx";
import { EmptyState } from "@cc/ui/empty-state.tsx";
import { Icon } from "@cc/ui/icon.tsx";
import { IconButton, iconButton } from "@cc/ui/icon-button.tsx";
import { NeedsCard } from "@cc/ui/needs-card.tsx";
import { PRChip } from "@cc/ui/pr-chip.tsx";
import { ResultCard } from "@cc/ui/result-card.tsx";
import { RunMark } from "@cc/ui/run-mark.tsx";
import { Select } from "@cc/ui/select.tsx";
import { StatusDot } from "@cc/ui/status-dot.tsx";
import { Textarea } from "@cc/ui/textarea.tsx";
import { ToolGroup, toolRule } from "@cc/ui/tool-group.tsx";
import { ToolRow, toolCall } from "@cc/ui/tool-row.tsx";
import { detailsPanelId } from "../../components/layout/details-panel.tsx";
import { stampAgo } from "../../components/layout/rail-state.ts";
import { launchActions, launchFlight } from "../../lib/launch-styles.ts";
import { now, shortAge } from "../../primitives/clock.ts";
import { postVerb } from "../../api/actions.ts";
import { draftFor, saveDraft } from "./session-log.ts";
import type { CallGroup, LogLine } from "@cc/wire/transcripts.ts";
import type { Confirm, SessionPage, SessionTurn } from "@cc/wire/view.ts";

const prose = "max-w-[70ch] text-read leading-read text-pretty text-fg";
const detailsMarker = "list-none [&::-webkit-details-marker]:hidden";
const diffRow: Record<string, string> = {
  add: "bg-add-soft shadow-[inset_2px_0_var(--color-add)]",
  del: "bg-del-soft shadow-[inset_2px_0_var(--color-del)]",
};

const youMeta = (who: string, at: string) => (at ? `${who} · ${shortAge(at)}` : who);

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
          <code class="rounded-xs bg-code-bg px-[0.4em] py-[0.12em] font-mono text-[0.875em] tracking-normal text-fg shadow-[inset_0_0_0_1px_var(--color-border)] [font-variant-ligatures:none]">
            {s.text}
          </code>
        </Show>
      )}
    </For>
  );
}

function SayBlocks(props: { line: LogLine }) {
  return (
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
  );
}

function callMeta(line: LogLine) {
  if (line.failed || !(line.added || line.removed)) return line.result;
  return [line.added && `+${line.added}`, line.removed && `−${line.removed}`].filter(Boolean).join(" ");
}

function CallRow(props: { line: LogLine }) {
  return <ToolRow verb={props.line.verb} target={props.line.arg} meta={callMeta(props.line)} failed={props.line.failed} expandable />;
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
              <ToolRow
                verb={props.line.verb}
                target={
                  <Show when={props.line.href} fallback={props.line.arg}>
                    <a href={props.line.href} target="_blank" rel="noopener">
                      {props.line.arg}
                    </a>
                  </Show>
                }
                meta={props.line.result}
              />
              <Show when={props.line.checks.length}>
                <ul class={`${toolRule} m-0 list-none p-0`}>
                  <For each={props.line.checks}>
                    {(c) => (
                      <li class="flex h-[22px] items-center gap-2 text-[12.5px] text-muted" data-glyph={c.conclusion}>
                        <span class="min-w-0 flex-1 truncate">{c.name}</span>
                        <span class="font-mono text-[11px] text-meta tabular-nums">{c.elapsed}</span>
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
          <details class={`line call ${toolCall}`}>
            <summary class={`cursor-pointer rounded-[10px] hover:[&>span]:bg-hover ${detailsMarker}`}>
              <CallRow line={props.line} />
            </summary>
            <div class="mt-1.5 mb-2 ml-[34px]">
              <Show when={props.line.output}>
                <pre
                  class={[
                    "m-0 max-h-[228px] overflow-auto rounded-lg bg-code-bg px-[18px] py-3.5 font-mono text-[13px] leading-[1.75] whitespace-pre-wrap shadow-[inset_0_0_0_1px_var(--color-border-soft)] [overflow-wrap:anywhere]",
                    props.line.failed ? "text-s-failed-ink" : "text-fg",
                  ]}
                >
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
        <SayBlocks line={props.line} />
      </div>
    </Show>
  );
}

function CallGroupView(props: { group: CallGroup }) {
  return (
    <ToolGroup summary={props.group.mix} failed={props.group.failed ? `${props.group.failed} failed` : ""}>
      <For each={props.group.lines}>{(l) => <LogLineView line={l} />}</For>
    </ToolGroup>
  );
}

function RunItems(props: { turn: SessionTurn }) {
  return (
    <For each={props.turn.log.phases}>
      {(phase) => (
        <div class="flex flex-col gap-5 [&>.line:not(.line-say)+.line:not(.line-say)]:-mt-5">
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
                <CallGroupView group={item.group} />
              </Show>
            )}
          </For>
        </div>
      )}
    </For>
  );
}

function ResultFoot(props: { turn: SessionTurn }) {
  return (
    <>
      <For each={props.turn.result?.stats ?? []}>{(s) => <span>{s}</span>}</For>
      <Show when={props.turn.result?.prurl}>
        {(href) => (
          <span class="ml-auto">
            <PRChip href={href()} label={props.turn.result?.pr_label || "PR"} />
          </span>
        )}
      </Show>
    </>
  );
}

function TurnResult(props: { turn: SessionTurn; expired: boolean }) {
  const result = () => props.turn.result;
  return (
    <ResultCard
      worked={result()?.worked || props.turn.log.worked.label || "Worked"}
      label={props.turn.run}
      diffstat={result()?.diffstat}
      expired={props.expired}
      run={<RunItems turn={props.turn} />}
      foot={result() ? <ResultFoot turn={props.turn} /> : undefined}
    >
      {props.turn.log.final ? <Show when={props.turn.log.final}>{(line) => <SayBlocks line={line()} />}</Show> : undefined}
    </ResultCard>
  );
}

export function ReaderTranscript(props: { page: SessionPage; live: (path: string) => JSX.Element }) {
  const stream = () =>
    props.page.turns
      .slice()
      .reverse()
      .find((t) => t.log.stream_path)?.log.stream_path ?? "";
  const latest = (turn: SessionTurn) => props.page.turns[props.page.turns.length - 1] === turn;
  const live = (turn: SessionTurn) => latest(turn) && props.page.agent_running && !props.page.settled;
  const expired = (turn: SessionTurn) =>
    props.page.insights.runs.some((r) => r.id === turn.result?.run_id && r.log_expired);
  return (
    <div data-part="transcript" class="flex flex-col gap-5">
      <Show when={props.page.prompt.kept}>
        <Bubble meta={youMeta(props.page.copy.you_meta, props.page.prompt.at)}>{props.page.prompt.text}</Bubble>
      </Show>
      <Show when={props.page.empty}>
        <EmptyState>{props.page.copy.empty_log}</EmptyState>
      </Show>
      <For each={props.page.turns}>
        {(turn) => (
          <>
            <Show when={turn.you}>
              <Bubble meta={youMeta(props.page.copy.you_meta, turn.you_at)}>{turn.you}</Bubble>
            </Show>
            <Show
              when={live(turn)}
              fallback={
                <Show when={turn.result || turn.log.phases.length}>
                  <TurnResult turn={turn} expired={expired(turn)} />
                </Show>
              }
            >
              <Show when={turn.run}>
                <RunMark>{turn.run}</RunMark>
              </Show>
              <RunItems turn={turn} />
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
      <For each={props.page.pending_messages}>
        {(m) => (
          <Bubble meta={props.page.copy.queued_meta} queued>
            {m}
          </Bubble>
        )}
      </For>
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
      key: a.key.toUpperCase(),
      onSelect: () => props.verbs.act(a.verb),
    })),
    ...(props.page.fix_ci ? [{ label: "Fix CI", group: "more", onSelect: () => props.verbs.setFixing(true) }] : []),
    ...(props.page.prurl
      ? [{ label: `Open PR #${row().pr_number}`, group: "more", key: "O", onSelect: () => window.open(props.page.prurl, "_blank", "noopener") }]
      : []),
    ...(props.page.raw || props.page.insights_on
      ? [{ label: "Transcript", group: "views", onSelect: () => navigate(props.page.transcript_path) }]
      : []),
    { label: "Raw log", group: "views", onSelect: () => navigate(props.page.raw_path) },
    { label: "Insights", group: "views", onSelect: () => navigate(props.page.insights_path) },
  ];
  return (
    <header data-part="sh" class="flex min-h-(--bar-h) items-center gap-1.5 py-2 pr-3 pl-14 max-phone:gap-0.5 max-phone:py-1.5 max-phone:pr-1.5 max-phone:pl-1">
      <a data-component="icon-button" class={`${iconButton} min-phone:hidden`} href="/" aria-label="Back to sessions">
        <Icon name="back" />
      </a>
      <div data-part="sh-main" class="min-w-0 flex-1">
        <div data-part="sh-line" class="flex min-w-0 items-center gap-3 max-phone:gap-2">
          <h1 data-part="sh-title" class="m-0 truncate text-title font-semibold tracking-[-0.012em] max-phone:text-md">
            {row().title || props.page.ref}
          </h1>
          <span class="contents max-phone:text-sm">
            <StatusDot word={row().glyph} pulse={row().alive}>
              {row().label}
            </StatusDot>
          </span>
        </div>
        <div data-part="sh-meta" class="mt-px flex min-w-0 gap-1.5 overflow-hidden font-mono text-xs tracking-normal whitespace-nowrap text-meta [font-variant-ligatures:none] max-phone:hidden [&>span]:min-w-0 [&>span]:truncate [&>span+span]:before:mr-1.5 [&>span+span]:before:text-border-strong [&>span+span]:before:content-['/']">
          <span title={row().repo}>{row().repo}</span>
          <Show when={row().branch}>
            <span title={row().branch}>{row().branch}</span>
          </Show>
          <Show when={row().worktree}>
            <span title={row().worktree}>{row().worktree}</span>
          </Show>
          <Show when={props.page.launched}>
            {(at) => (
              <span data-part="sh-age" class="font-sans tracking-[-0.006em] before:content-['·']!">
                Launched {stampAgo(at().stamp, now())}
              </span>
            )}
          </Show>
        </div>
      </div>
      <a
        data-component="button"
        data-variant="ghost"
        class={[button({ variant: "ghost" }), "mr-0.5"]}
        href={props.page.review ? props.page.transcript_path : props.page.changes_path}
        data-key="d"
        title="Open the review  D"
        aria-current={props.page.review ? "page" : undefined}
      >
        <Icon name="diff" class="size-3.5" />
        <span class="max-phone:hidden">Review</span>
        <span data-part="review-count" class="font-normal tabular-nums text-meta">
          {props.page.review_files}
        </span>
      </a>
      <IconButton icon="panel" label="Details" title="Details  \" popovertarget={detailsPanelId} class="in-[[data-session]:has(#details-panel:popover-open)]:bg-hover in-[[data-session]:has(#details-panel:popover-open)]:text-fg" />
      <DropdownMenu label="Session actions" title="Session" icon="more" component="icon-button" triggerClass={iconButton} items={items()} />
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

function Composer(props: { page: SessionPage }) {
  const ticket = () => props.page.row.url;
  const [text, setText] = createSignal(() => draftFor(ticket()), { name: "composer-text" });
  const [model, setModel] = createSignal(() => props.page.model, { name: "composer-model" });
  const [effort, setEffort] = createSignal(() => props.page.effort, { name: "composer-effort" });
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
      data-part="composer"
      class="flex flex-col rounded-composer bg-raised shadow-[0_0_0_1px_var(--color-border),0_1px_3px_var(--color-shadow-hairline)] transition-[box-shadow] duration-(--motion-fast) ease-(--ease-out) focus-within:shadow-[0_0_0_1px_var(--color-border-strong),0_1px_3px_var(--color-shadow-hairline)]"
      onSubmit={(e) => {
        e.preventDefault();
        void send();
      }}
    >
      <textarea
        class="block min-h-[68px] w-full resize-none border-0 bg-transparent px-5 pt-[18px] pb-1 text-read leading-[1.55] text-fg placeholder:text-meta focus-visible:shadow-none focus-visible:outline-none"
        rows={2}
        data-key="enter"
        value={text()}
        placeholder={props.page.copy.composer_placeholder}
        aria-label={props.page.copy.composer_label}
        onInput={(e) => {
          setText(e.currentTarget.value);
          saveDraft(ticket(), e.currentTarget.value);
        }}
      />
      <div class="flex items-center gap-0.5 px-3 pt-1 pb-3">
        <IconButton icon="plus" label="Attach" title="Attach (not available yet)" disabled />
        <IconButton icon="shield" label="Permissions" title="Permissions (not available yet)" disabled />
        <span class="flex-1" />
        <Select
          variant="chip"
          class="font-[500] text-fg"
          label="Model"
          title="Model for the next run"
          value={model()}
          onChange={setModel}
          options={props.page.models}
        />
        <Select
          variant="chip"
          label="Effort"
          title="Effort for the next run"
          valueSuffix=" effort"
          value={effort()}
          onChange={setEffort}
          options={props.page.efforts}
        />
        <IconButton icon="mic" label="Dictate" title="Dictate (not available yet)" disabled />
        <button
          class="ml-1 inline-grid size-[34px] flex-none cursor-pointer place-items-center rounded-[50%] border-0 bg-accent text-accent-on transition-[background-color,color] duration-(--motion-fast) ease-(--ease-out) hover:bg-accent-hover focus-visible:shadow-focus disabled:cursor-default disabled:bg-border-strong disabled:text-raised"
          type="submit"
          aria-label={props.page.copy.send_label}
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
    <div data-part="dock" class="mx-auto flex w-full max-w-(--col-w) flex-col gap-2.5 px-14 pb-3.5 max-phone:px-2.5 max-phone:pb-[calc(10px+env(safe-area-inset-bottom))]">
      <Show when={props.page.card}>
        {(card) => (
          <NeedsCard tone={card().tone} glyph={props.page.row.glyph} word={card().word} title={card().title} why={card().why}>
            <For each={card().actions}>
              {(a) => (
                <Button variant={a.primary ? "primary" : "default"} onClick={() => props.verbs.act(a.verb)}>
                  {a.label}
                </Button>
              )}
            </For>
          </NeedsCard>
        )}
      </Show>
      <For each={props.page.actions.filter((a) => a.pending)}>
        {(a) => (
          <p class="m-0 flex items-center gap-2 text-sm text-muted" data-pending-verb={a.verb}>
            <StatusDot word="pending" />
            {a.label} {props.page.copy.pending_note}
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
      <Show when={props.page.machine || props.page.row.worktree || props.page.row.branch}>
        <div data-part="where" class="flex min-w-0 flex-wrap gap-x-[22px] gap-y-1.5 px-5 text-md text-muted">
          <Show when={props.page.machine}>
            <span class="inline-flex min-w-0 items-center gap-[7px]">
              <Icon name="machine" class="size-[15px] text-icon" />
              <span class="truncate">{props.page.machine}</span>
            </span>
          </Show>
          <Show when={props.page.row.worktree}>
            <span class="inline-flex min-w-0 items-center gap-[7px]">
              <Icon name="folder" class="size-[15px] text-icon" />
              <span class="truncate">{props.page.row.worktree}</span>
            </span>
          </Show>
          <Show when={props.page.row.branch}>
            <span class="inline-flex min-w-0 items-center gap-[7px]">
              <Icon name="branch" class="size-[15px] text-icon" />
              <span class="truncate">{props.page.row.branch}</span>
            </span>
          </Show>
        </div>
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
