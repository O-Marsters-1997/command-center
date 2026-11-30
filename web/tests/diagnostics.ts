import { captureArtifact } from "@solidjs/diagnostics";
import { expect } from "vitest";

export async function interact(scenario: string, step: () => void | Promise<void>) {
  const { artifact } = await captureArtifact(step, { scenario });
  expect(artifact).toHaveNoDiagnostics();
}
