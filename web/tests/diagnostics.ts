import { captureArtifact, type NoDiagnosticsOptions } from "@solidjs/diagnostics";
import { expect } from "vitest";

export async function interact(scenario: string, step: () => void | Promise<void>, options?: NoDiagnosticsOptions) {
  const { artifact } = await captureArtifact(step, { scenario });
  expect(artifact).toHaveNoDiagnostics({ ...options, allow: [...(options?.allow ?? []), "HOT_SCOPE_TIME"] });
}
