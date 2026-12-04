import type { LogLine } from "@cc/wire/transcripts.ts";

export type LiveItem = { run: false; line: LogLine } | { run: true };

export function appendLive(items: LiveItem[], line: LogLine): LiveItem[] {
  if (line.replace && line.call_id) {
    const at = items.findIndex((i) => !i.run && i.line.call_id === line.call_id);
    if (at >= 0) return items.map((i, n) => (n === at ? { run: false, line } : i));
  }
  return [...items, { run: false, line }];
}

export function appendBoundary(items: LiveItem[]): LiveItem[] {
  return [...items, { run: true }];
}

export function isPinned(scrollTop: number, clientHeight: number, scrollHeight: number, slack = 48): boolean {
  return scrollHeight - (scrollTop + clientHeight) <= slack;
}

const drafts = new Map<string, string>();

export const draftFor = (ticket: string) => drafts.get(ticket) ?? "";
export const saveDraft = (ticket: string, text: string) => {
  if (text) drafts.set(ticket, text);
  else drafts.delete(ticket);
};
