const code = /\[[A-Z][A-Z0-9]*(?:_[A-Z0-9]+)+\]/;

export function diagnosticLines(messages: readonly string[]): string[] {
  return messages.filter((m) => code.test(m));
}
