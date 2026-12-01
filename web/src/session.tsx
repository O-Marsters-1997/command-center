import { createEffect, createSignal, Errored, For, Loading, onSettled, Show } from "solid-js";
import { useLocation, useParams } from "@solidjs/router";
import { Dialog } from "./ui/dialog.tsx";
import { Glyph } from "./ui/glyph.tsx";
import { Button } from "./ui/button.tsx";
import { Rightbar } from "./ui/rightbar.tsx";
import { useView } from "./view.ts";
import { postVerb } from "./verbs.ts";
import { appendBoundary, appendLive, draftFor, isPinned, saveDraft, type LiveItem } from "./session-log.ts";
import type { LogLine, SessionPage, StackLink } from "./wire/view.ts";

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
          <code class="code-chip">{s.text}</code>
        </Show>
      )}
    </For>
  );
}

export function LogLineView(props: { line: LogLine }) {
  return (
    <Show
      when={props.line.shape === "say"}
      fallback={
        <Show
          when={props.line.shape === "skill"}
          fallback={
            <Show
              when={props.line.shape === "record"}
              fallback={
                <details
                  class={`line line-${props.line.kind} call`}
                  data-glyph={props.line.failed ? "failed" : undefined}
                >
                  <summary class="call-head">
                    <span class="call-verb">{props.line.verb}</span>
                    <Show when={props.line.arg}>
                      <code class="call-arg">{props.line.arg}</code>
                    </Show>
                    <span class="call-res">
                      <Show
                        when={!props.line.failed && (props.line.added || props.line.removed)}
                        fallback={props.line.result}
                      >
                        <span class="diff-plus">+{props.line.added}</span>{" "}
                        <span class="diff-minus">−{props.line.removed}</span>
                      </Show>
                    </span>
                  </summary>
                  <div class="call-body">
                    <Show when={props.line.arg}>
                      <pre class="call-out call-in">{props.line.arg}</pre>
                    </Show>
                    <Show when={props.line.output}>
                      <pre class="call-out">{props.line.output}</pre>
                    </Show>
                    <Show when={props.line.diff.length}>
                      <div class="call-diff">
                        <For each={props.line.diff}>
                          {(d) => <div class={`diff-row diff-${d.op}`}>{d.text}</div>}
                        </For>
                      </div>
                    </Show>
                  </div>
                </details>
              }
            >
              <div class={["line line-record", { "line-checks": props.line.checks.length > 0 }]}>
                <Show when={props.line.result}>
                  <span class="line-time font-mono">{props.line.result}</span>{" "}
                </Show>
                <span class="line-label">{props.line.verb}</span>
                <Show when={props.line.arg}>
                  {" "}
                  <Show when={props.line.href} fallback={props.line.arg}>
                    <a href={props.line.href} target="_blank" rel="noopener">
                      {props.line.arg}
                    </a>
                  </Show>
                </Show>
                <Show when={props.line.checks.length}>
                  <ul class="check-grid">
                    <For each={props.line.checks}>
                      {(c) => (
                        <li data-glyph={c.conclusion}>
                          <span class="check-name">{c.name}</span>
                          <span class="check-elapsed font-mono">{c.elapsed}</span>
                          <Show when={c.details_url}>
                            <a class="check-output" href={c.details_url} target="_blank" rel="noopener">
                              output
                            </a>
                          </Show>
                        </li>
                      )}
                    </For>
                  </ul>
                </Show>
              </div>
            </Show>
          }
        >
          <div class="line line-skill">
            <span class="skill-pill">{props.line.verb}</span>
            <Show when={props.line.arg}> {props.line.arg}</Show>
          </div>
        </Show>
      }
    >
      <div class="line line-say prose">
        <For each={props.line.blocks}>
          {(b) => (
            <Show
              when={b.list}
              fallback={
                <For each={b.items}>
                  {(item) => (
                    <p>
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

function LiveLog(props: { path: string }) {
  const [items, setItems] = createSignal<LiveItem[]>([]);
  let end!: HTMLDivElement;
  let pinned = true;

  const onScroll = () => {
    const el = document.documentElement;
    pinned = isPinned(el.scrollTop, el.clientHeight, el.scrollHeight);
  };
  onSettled(() => {
    window.addEventListener("scroll", onScroll, { passive: true });
    return () => window.removeEventListener("scroll", onScroll);
  });

  createEffect(
    () => props.path,
    (path) => {
      setItems([]);
      const source = new EventSource(path);
      source.onmessage = (e) => setItems((prev) => appendLive(prev, JSON.parse(e.data) as LogLine));
      source.addEventListener("run", () => setItems((prev) => appendBoundary(prev)));
      return () => source.close();
    },
  );
  createEffect(
    () => items().length,
    () => {
      if (pinned) end.scrollIntoView({ block: "end" });
    },
  );

  return (
    <div class="run-log-live">
      <For each={items()}>
        {(item) => (
          <Show when={!item.run} fallback={<hr class="run-boundary" />}>
            <LogLineView line={(item as { line: LogLine }).line} />
          </Show>
        )}
      </For>
      <div ref={end} />
    </div>
  );
}

function Transcript(props: { page: SessionPage }) {
  const live = () =>
    props.page.turns
      .slice()
      .reverse()
      .find((t) => t.log.stream_path)?.log.stream_path ?? "";
  return (
    <>
      <Show when={props.page.empty}>
        <p class="text-muted">Nothing to show yet: no run has written a log.</p>
      </Show>
      <div class="run-thread">
        <For each={props.page.turns}>
          {(turn) => (
            <>
              <Show when={turn.you}>
                <div class="line line-you">
                  <span class="line-label">you</span> {turn.you}
                </div>
              </Show>
              <div class="run-work">
                <For each={turn.log.phases}>
                  {(phase) => (
                    <section class="phase">
                      <header class="phase-head flex items-baseline gap-2">
                        <Show when={phase.skill} fallback={<span class="phase-skill">start</span>}>
                          <span class="skill-pill">{phase.skill}</span>
                        </Show>
                        <Show when={phase.note}>
                          <span class="phase-note">{phase.note}</span>
                        </Show>
                        <span class="phase-rule" />
                        <span class="phase-at">{phase.at}</span>
                      </header>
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
                            <details class="fold">
                              <summary>
                                <span class="fold-count">
                                  {item.group.calls} tool call{item.group.calls === 1 ? "" : "s"}
                                </span>
                                <Show when={item.group.failed}>
                                  {" "}
                                  <span class="fold-fail">· {item.group.failed} failed</span>
                                </Show>{" "}
                                <span class="fold-mix">{item.group.mix}</span>
                              </summary>
                              <div class="fold-body">
                                <For each={item.group.lines}>{(l) => <LogLineView line={l} />}</For>
                              </div>
                            </details>
                          </Show>
                        )}
                      </For>
                    </section>
                  )}
                </For>
              </div>
              <Show when={turn.log.final}>
                <section class="run-final" aria-label="Result">
                  <h2 class="run-final-label">
                    <Glyph word={props.page.row.glyph} />
                    Result
                  </h2>
                  <LogLineView line={turn.log.final as LogLine} />
                </section>
              </Show>
              <Show when={turn.ask}>
                <div class="line line-ask">
                  <span class="line-label">ask</span>
                  <span class="ask-text">{turn.ask}</span>
                </div>
              </Show>
            </>
          )}
        </For>
        <Show when={live()}>
          <LiveLog path={live()} />
        </Show>
      </div>
    </>
  );
}

function RawLogTable(props: { page: SessionPage }) {
  return (
    <Show when={props.page.raw_log.total} fallback={<p class="text-muted">No log was kept for this run.</p>}>
      <form
        class="flex flex-wrap items-center gap-2 mb-3"
        method="get"
        action={props.page.transcript_path}
        role="search"
      >
        <input type="hidden" name="log" value="raw" />
        <select name="kind" aria-label="kind">
          <option value="">all kinds</option>
          <For each={props.page.raw_log.types}>
            {(t) => (
              <option value={t} selected={t === props.page.raw_log.filter.type}>
                {t}
              </option>
            )}
          </For>
        </select>
        <input
          type="search"
          name="q"
          value={props.page.raw_log.filter.query}
          placeholder="Search the log"
          aria-label="search the log"
          autocomplete="off"
        />
        <button class="btn" type="submit">
          Filter
        </button>
        <span class="text-muted text-xs">
          {props.page.raw_log.lines.length} of {props.page.raw_log.total} lines
        </span>
      </form>
      <Show
        when={props.page.raw_log.lines.length}
        fallback={<p class="text-muted">No lines match this filter.</p>}
      >
        <div class="table-frame">
          <table class="raw-table w-full" aria-label="raw log">
            <thead>
              <tr>
                <th scope="col">time</th>
                <th scope="col">kind</th>
                <th scope="col">tool</th>
                <th scope="col">summary</th>
              </tr>
            </thead>
            <tbody>
              <For each={props.page.raw_log.lines}>
                {(l) => (
                  <tr id={`raw-${l.N}`}>
                    <td class="font-mono">
                      <Show when={l.Failed}>
                        <Glyph word="failed" />{" "}
                      </Show>
                      {l.At}
                    </td>
                    <td>{l.Type}</td>
                    <td class="font-mono">{l.Tool}</td>
                    <td class="raw-summary">
                      <details>
                        <summary>{l.Summary}</summary>
                        <pre class="raw-log">{l.JSON}</pre>
                      </details>
                    </td>
                  </tr>
                )}
              </For>
            </tbody>
          </table>
        </div>
      </Show>
    </Show>
  );
}

function Insights(props: { page: SessionPage }) {
  return (
    <section aria-label="Ticket insights" class="flex flex-col gap-4">
      <div class="pulse-tiles mt-0">
        <For each={props.page.insights.figures}>
          {(f) => (
            <div class="pulse-tile">
              <span class="pulse-tile-label">{f.label}</span>
              <b class="pulse-tile-figure">{f.value}</b>
            </div>
          )}
        </For>
      </div>
      <div class="pulse-card">
        <h2>Spend</h2>
        <Show when={props.page.insights.spent} fallback={<p class="text-muted">No run has finished yet.</p>}>
          <cc-insights-chart mode="ticket" src={props.page.insights.chart_src}>
            Loading chart…
          </cc-insights-chart>
        </Show>
      </div>
      <div class="pulse-card">
        <h2>Stage share</h2>
        <Show
          when={props.page.insights.stages.length}
          fallback={<p class="text-muted">Not recorded: this ticket's runs carry no skill phases.</p>}
        >
          <ul class="pulse-limits" aria-label="stage share">
            <For each={props.page.insights.stages}>
              {(s) => (
                <li class="pulse-limit">
                  <span class="flex items-baseline justify-between gap-2">
                    <span class="stage-key" data-stage={s.hue}>
                      {s.label}
                    </span>
                    <b class="tabular-nums">
                      {s.pct} <span class="text-muted font-normal">{s.tokens}</span>
                    </b>
                  </span>
                  <span class="meter" aria-hidden="true">
                    <span
                      class="meter-fill"
                      data-top={s.top ? "" : undefined}
                      style={{ width: `${s.width}%` }}
                    />
                  </span>
                </li>
              )}
            </For>
          </ul>
        </Show>
      </div>
      <div class="pulse-card">
        <h2>Tool use</h2>
        <Show
          when={props.page.insights.tools.length}
          fallback={<p class="text-muted">No tool calls recorded.</p>}
        >
          <ul class="pulse-limits" aria-label="tool use">
            <For each={props.page.insights.tools}>
              {(t) => (
                <li class="pulse-limit">
                  <span class="flex items-baseline justify-between gap-2">
                    <span class="font-mono">{t.name}</span>
                    <b class="tabular-nums">{t.calls}</b>
                  </span>
                  <span
                    class="meter"
                    role="meter"
                    aria-valuenow={t.pct}
                    aria-valuemin={0}
                    aria-valuemax={100}
                    aria-label={t.name}
                  >
                    <span class="meter-fill" style={{ width: `${t.pct}%` }} />
                  </span>
                </li>
              )}
            </For>
          </ul>
        </Show>
      </div>
      <div class="pulse-card">
        <h2>Runs</h2>
        <Show when={props.page.insights.runs.length} fallback={<p class="text-muted">No runs yet.</p>}>
          <div class="table-frame">
            <table class="w-full" aria-label="runs">
              <thead>
                <tr>
                  <th scope="col">step</th>
                  <th scope="col">start</th>
                  <th scope="col">duration</th>
                  <th scope="col">tokens</th>
                  <th scope="col">tool calls</th>
                  <th scope="col">outcome</th>
                </tr>
              </thead>
              <tbody>
                <For each={props.page.insights.runs}>
                  {(r) => (
                    <tr>
                      <td>
                        <details>
                          <summary>{r.step}</summary>
                          <p class="text-muted text-xs">{r.mix || "No tool calls."}</p>
                          <a href={`${props.page.transcript_path}?run=${r.id}`}>Open transcript</a>
                        </details>
                      </td>
                      <td class="font-mono">{r.start}</td>
                      <td class="font-mono">{r.duration}</td>
                      <td class="font-mono">{r.tokens}</td>
                      <td class="font-mono">{r.tool_calls}</td>
                      <td>{r.outcome}</td>
                    </tr>
                  )}
                </For>
              </tbody>
            </table>
          </div>
        </Show>
      </div>
    </section>
  );
}

function StackList(props: { links: StackLink[] }) {
  return (
    <ul class="stack-list">
      <For each={props.links}>
        {(l) => (
          <li>
            <Show
              when={l.path}
              fallback={
                <span class="stack-row">
                  <StackRow link={l} />
                </span>
              }
            >
              <a class="stack-row" href={l.path} aria-current={l.current ? "page" : undefined}>
                <StackRow link={l} />
              </a>
            </Show>
          </li>
        )}
      </For>
    </ul>
  );
}

function StackRow(props: { link: StackLink }) {
  return (
    <>
      <Show when={props.link.glyph}>
        <Glyph word={props.link.glyph} />
      </Show>
      <span class="stack-row-ref">{props.link.ref}</span>
      <span class="stack-row-title">{props.link.title || props.link.ref}</span>
      <span class="stack-row-tail">
        {props.link.metric || (props.link.wave ? `wave ${props.link.wave}` : "")}
      </span>
      <Show when={props.link.label}>
        <span class="sr-only">{props.link.label}</span>
      </Show>
    </>
  );
}

function StackDetails(props: { page: SessionPage }) {
  const stack = () => props.page.stack;
  return (
    <>
      <Show when={stack().feature}>
        <header class="flex flex-col gap-2">
          <h2 class="stack-title">
            <span>{stack().feature}</span>
          </h2>
          <div class="stack-progress">
            <span
              class="meter"
              data-glyph="done"
              role="meter"
              aria-valuenow={stack().merged_percent}
              aria-valuemin={0}
              aria-valuemax={100}
              aria-label={`${stack().merged} of ${stack().total} merged`}
            >
              <span class="meter-fill" style={{ width: `${stack().merged_percent}%` }} />
            </span>
            <span class="font-mono">
              {stack().merged}/{stack().total} merged
            </span>
          </div>
          <nav class="stack-links" aria-label="Feature views">
            <a href={stack().graph_path}>Graph</a>
            <a href={stack().board_path}>Board</a>
          </nav>
        </header>
      </Show>
      <section class="stack-section" aria-labelledby="stack-this">
        <h3 id="stack-this" class="stack-heading">
          This ticket
        </h3>
        <Show when={stack().blockers.length}>
          <p class="stack-sub">Blocked by</p>
          <StackList links={stack().blockers} />
        </Show>
        <Show when={stack().unlocks.length}>
          <p class="stack-sub">Merging it unlocks</p>
          <StackList links={stack().unlocks} />
        </Show>
        <Show when={!stack().blockers.length && !stack().unlocks.length}>
          <p class="stack-none">Nothing blocks it and nothing waits on it.</p>
        </Show>
      </section>
      <dl class="stack-props">
        <dt>PR</dt>
        <dd>
          <Show when={props.page.prurl} fallback="—">
            <a href={props.page.prurl} target="_blank" rel="noopener">
              #{props.page.row.pr_number}
            </a>
          </Show>
        </dd>
        <dt>Checks</dt>
        <dd>
          <Show when={props.page.row.checks_total} fallback="—">
            {props.page.row.checks_passed}/{props.page.row.checks_total} passing
          </Show>
        </dd>
        <dt>Spend</dt>
        <dd class="font-mono">
          <Show when={props.page.row.spend_pct_week > 0} fallback="—">
            {props.page.row.spend_pct_week.toFixed(2)}% of week
          </Show>
        </dd>
      </dl>
      <details class="stack-fold stack-edit">
        <summary>Edit blockers</summary>
        <form method="post" action="/ticket" class="stack-form">
          <input type="hidden" name="ticket" value={props.page.row.url} />
          <input type="hidden" name="branch" value={props.page.row.branch} />
          <input type="hidden" name="return" value={props.page.transcript_path} />
          <fieldset class="stack-fields">
            <legend class="sr-only">Blockers</legend>
            <For each={props.page.row.blocked_by}>
              {(b) => <input type="text" name="blocked_by" value={b} aria-label="blocked by" />}
            </For>
            <input type="text" name="blocked_by" placeholder="add a blocker URL" aria-label="add a blocker" />
          </fieldset>
          <button type="submit" class="btn">
            save
          </button>
        </form>
      </details>
    </>
  );
}

function StackActivity(props: { page: SessionPage }) {
  const stack = () => props.page.stack;
  return (
    <Show when={stack().feature} fallback={<p class="stack-none">Not part of a feature.</p>}>
      <section class="stack-section" aria-labelledby="stack-live">
        <h3 id="stack-live" class="stack-heading">
          In flight <span class="stack-count">{stack().in_flight.length}</span>
        </h3>
        <Show when={stack().in_flight.length} fallback={<p class="stack-none">Nothing is running in this feature.</p>}>
          <StackList links={stack().in_flight} />
        </Show>
        <For each={stack().folds}>
          {(f) => (
            <Show when={f.links.length}>
              <details class="stack-fold">
                <summary>
                  {f.label}
                  <span class="stack-count">{f.links.length}</span>
                </summary>
                <StackList links={f.links} />
              </details>
            </Show>
          )}
        </For>
      </section>
    </Show>
  );
}

function StackPanel(props: { page: SessionPage }) {
  return (
    <Rightbar
      inProgress={props.page.stack.in_flight.length}
      details={<StackDetails page={props.page} />}
      activity={<StackActivity page={props.page} />}
    />
  );
}

function Composer(props: { page: SessionPage }) {
  const ticket = () => props.page.row.url;
  const [text, setText] = createSignal(() => draftFor(ticket()));
  const [model, setModel] = createSignal(() => props.page.model);
  const [effort, setEffort] = createSignal("");
  const [error, setError] = createSignal("");

  const send = async () => {
    const prompt = text().trim();
    if (!prompt) return;
    try {
      await postVerb({
        ticket: ticket(),
        from: "session",
        verb: "follow-up",
        prompt,
        model: model(),
        effort: effort(),
      });
      setText("");
      saveDraft(ticket(), "");
      setError("");
    } catch (e) {
      setError((e as Error).message);
    }
  };

  return (
    <Show when={props.page.follow_up}>
      <form
        class="composer"
        onSubmit={(e) => {
          e.preventDefault();
          void send();
        }}
      >
        <textarea
          rows={2}
          data-key="enter"
          required
          value={text()}
          placeholder={
            props.page.awaiting_input
              ? "Answer the agent's question…"
              : props.page.agent_running
                ? "Send the running agent a message…"
                : "Send this run a follow-up prompt…"
          }
          aria-label={props.page.awaiting_input ? "reply" : "follow-up prompt"}
          onInput={(e) => {
            setText(e.currentTarget.value);
            saveDraft(ticket(), e.currentTarget.value);
          }}
        />
        <div class="composer-bar">
          <label class="picker">
            <span class="sr-only">Model</span>
            <select value={model()} onChange={(e) => setModel(e.currentTarget.value)}>
              <For each={props.page.models}>{(m) => <option value={m}>{m}</option>}</For>
            </select>
          </label>
          <span class="sep" />
          <label class="picker">
            <span class="sr-only">Effort</span>
            <select value={effort()} onChange={(e) => setEffort(e.currentTarget.value)}>
              <option value="">Default effort</option>
              <For each={props.page.efforts}>{(f) => <option value={f}>{f}</option>}</For>
            </select>
          </label>
          <span class="sep" />
          <span class="picker" title={props.page.row.worktree}>
            Worktree
          </span>
          <button class="btn-send" type="submit" aria-label={props.page.awaiting_input ? "Reply" : "Send"}>
            Send
          </button>
        </div>
        <Show when={error()}>
          <p class="text-muted" role="alert">
            {error()}
          </p>
        </Show>
      </form>
    </Show>
  );
}

function Actions(props: { page: SessionPage }) {
  const [confirming, setConfirming] = createSignal<{ verb: string; text: string } | null>(null);
  const [fixing, setFixing] = createSignal(false);
  const [fixPrompt, setFixPrompt] = createSignal(() => props.page.fix_ci_prompt);
  const [error, setError] = createSignal("");

  const run = async (fields: Record<string, string>) => {
    try {
      await postVerb({ ticket: props.page.row.url, from: "session", ...fields });
      setError("");
    } catch (e) {
      setError((e as Error).message);
    }
  };

  return (
    <div class="session-actions">
      <div class={["verbs", { callout: props.page.callout }]} data-glyph={props.page.row.glyph}>
        <For each={props.page.actions}>
          {(a) => (
            <span>
              <button
                class="btn"
                type="button"
                data-key={a.key || undefined}
                disabled={a.pending}
                onClick={() =>
                  a.confirm ? setConfirming({ verb: a.verb, text: a.confirm }) : void run({ verb: a.verb })
                }
              >
                {a.label}
              </button>
              <Show when={a.pending}>
                <span class="pending-mark" data-glyph="pending">
                  queued
                </span>
              </Show>
            </span>
          )}
        </For>
        <Show when={props.page.fix_ci}>
          <button type="button" class="btn" data-key="i" onClick={() => setFixing(true)}>
            Fix CI
          </button>
        </Show>
        <Show when={props.page.prurl}>
          <a class="btn" href={props.page.prurl} data-key="o" target="_blank" rel="noopener">
            Open PR
          </a>
        </Show>
        <Show when={props.page.has_log}>
          <a class="btn" href={props.page.raw_path}>
            Open log
          </a>
        </Show>
      </div>
      <Show when={error()}>
        <p class="text-muted" role="alert">
          {error()}
        </p>
      </Show>
      <Show when={props.page.agent_running}>
        <p class="composer-running" data-glyph="running">
          Agent is running
          <Show when={props.page.worked.stats}> · {props.page.worked.stats}</Show>
        </p>
      </Show>
      <For each={props.page.pending_messages}>
        {(m) => (
          <p class="pending-message" data-glyph="pending">
            <span class="text-muted">you</span> {m}
          </p>
        )}
      </For>
      <Dialog open={confirming() !== null} title="Confirm" onClose={() => setConfirming(null)}>
        <p>{confirming()?.text}</p>
        <div class="launch-actions">
          <Button variant="ghost" onClick={() => setConfirming(null)}>
            Cancel
          </Button>
          <Button
            variant="danger"
            onClick={() => {
              const c = confirming();
              setConfirming(null);
              if (c) void run({ verb: c.verb });
            }}
          >
            Confirm
          </Button>
        </div>
      </Dialog>
      <Dialog open={fixing()} title="Fix CI" onClose={() => setFixing(false)}>
        <p class="text-muted text-sm">The failed log of each red Actions check is attached when you send.</p>
        <ul class="launch-flight">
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
        <textarea
          rows={6}
          required
          aria-label="Prompt"
          value={fixPrompt()}
          onInput={(e) => setFixPrompt(e.currentTarget.value)}
        />
        <div class="launch-actions">
          <Button variant="ghost" onClick={() => setFixing(false)}>
            Cancel
          </Button>
          <Button
            variant="primary"
            onClick={() => {
              setFixing(false);
              void run({ verb: "follow-up", prompt: fixPrompt(), model: props.page.model });
            }}
          >
            Send
          </Button>
        </div>
      </Dialog>
    </div>
  );
}

function SessionBody(props: { page: SessionPage }) {
  const row = () => props.page.row;
  return (
    <article class="session has-rightbar" data-session={row().url}>
      <div class="session-main">
        <header class="session-head">
          <h1 class="session-ref">{row().title || props.page.ref}</h1>
          <p class="session-meta text-muted">
            <span class="badge" data-glyph={row().glyph}>
              <Glyph word={row().glyph} pulse={row().alive}>
                {row().label}
              </Glyph>
            </span>
            <span class="font-mono">
              {row().repo} {props.page.ref}
            </span>
            <Show when={row().branch}>
              <span class="font-mono" title={row().worktree || undefined}>
                {row().branch}
              </span>
            </Show>
            <Show when={props.page.prurl}>
              <a href={props.page.prurl} target="_blank" rel="noopener">
                PR #{row().pr_number}
              </a>
            </Show>
            <Show when={props.page.worked.label}>
              <span class="session-worked font-mono">
                {props.page.worked.label} {props.page.worked.stats}
              </span>
            </Show>
          </p>
          <Show when={props.page.callout && row().detail}>
            <p class="session-reason">{row().detail}</p>
          </Show>
          <Show when={props.page.protected_links.length}>
            <section class="session-protected" aria-label="Protected changes">
              <h2 class="text-sm font-medium">Protected changes</h2>
              <ul class="font-mono text-xs">
                <For each={props.page.protected_links}>
                  {(l) => (
                    <li>
                      <Show when={l.href} fallback={l.path}>
                        <a href={l.href} target="_blank" rel="noopener">
                          {l.path}
                        </a>
                      </Show>{" "}
                      <span class="text-muted">{l.rule}</span> +{l.added} −{l.deleted}
                    </li>
                  )}
                </For>
              </ul>
            </section>
          </Show>
        </header>
        <Show
          when={props.page.prompt.kept}
          fallback={
            <p class="prompt prompt-bar">
              <span class="prompt-label">Prompt</span>
              <span class="prompt-lead">
                {props.page.has_log ? "The prompt was not kept." : "No run has started yet."}
              </span>
            </p>
          }
        >
          <details class="prompt">
            <summary class="prompt-bar">
              <span class="prompt-label">Prompt</span>
              <span class="prompt-lead">{props.page.prompt.lead}</span>
              <Show when={props.page.launched}>
                <span class="prompt-age font-mono">{props.page.launched?.stamp}</span>
              </Show>
            </summary>
            <pre class="prompt-text">{props.page.prompt.text}</pre>
          </details>
        </Show>
        <Show when={props.page.steps.length}>
          <nav id="step-strip" class="flex items-center gap-2 mb-4 overflow-x-auto" aria-label="steps">
            <For each={props.page.steps}>
              {(s) => (
                <a
                  class="btn step-cell shrink-0 h-auto min-h-7 py-1 px-3 font-mono"
                  href={`${props.page.transcript_path}?run=${s.run_id}`}
                  title={s.model}
                  aria-current={props.page.selected?.run_id === s.run_id ? "page" : undefined}
                >
                  <Glyph word={s.glyph} pulse={s.live} />
                  <span>{s.round > 0 ? `${s.step} ${s.round}` : s.step}</span>
                  <span class="text-muted">
                    {s.wall}
                    <Show when={s.pct_week}> · {s.pct_week.toFixed(1)}%</Show>
                    <Show when={s.turns}> · {s.turns}t</Show>
                  </span>
                </a>
              )}
            </For>
          </nav>
        </Show>
        <nav class="pill-tabs" aria-label="log view">
          <a
            class="pill-tab"
            href={props.page.transcript_path}
            aria-current={!props.page.raw && !props.page.insights_on ? "page" : undefined}
          >
            Transcript
          </a>
          <a class="pill-tab" href={props.page.raw_path} aria-current={props.page.raw ? "page" : undefined}>
            Raw log
          </a>
          <a
            class="pill-tab"
            href={props.page.insights_path}
            aria-current={props.page.insights_on ? "page" : undefined}
          >
            Insights
          </a>
          <a class="pill-tab" href={props.page.changes_path}>
            Changes
          </a>
        </nav>
        <Show
          when={props.page.insights_on}
          fallback={
            <Show when={props.page.raw} fallback={<Transcript page={props.page} />}>
              <RawLogTable page={props.page} />
            </Show>
          }
        >
          <Insights page={props.page} />
        </Show>
        <Actions page={props.page} />
        <Composer page={props.page} />
      </div>
      <StackPanel page={props.page} />
    </article>
  );
}

export default function Session() {
  const params = useParams();
  const location = useLocation();
  const page = useView<SessionPage>(
    () => `/s/${params.owner}/${params.name}/${params.n}${location.search}`,
    "url",
  );
  return (
    <Errored
      fallback={
        <p class="text-muted" role="alert">
          This session could not be loaded.
        </p>
      }
    >
      <Loading fallback={<p class="text-muted">Loading…</p>}>
        <SessionBody page={page} />
      </Loading>
    </Errored>
  );
}
