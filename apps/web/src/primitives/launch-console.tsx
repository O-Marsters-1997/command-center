import { createSignal, Show } from "solid-js";
import { Alert } from "@cc/ui/alert.tsx";
import { Console } from "@cc/ui/console.tsx";
import type { EmptyState } from "@cc/wire/viewkit.ts";
import { launchWithDefaults, trackRepo } from "../api/actions.ts";

export function LaunchConsole(props: { state: EmptyState }) {
  const [failure, setFailure] = createSignal("", { name: "launch-console-failure" });
  const attempt = async (send: () => Promise<void>) => {
    setFailure("");
    try {
      await send();
    } catch (err) {
      setFailure(err instanceof Error ? err.message : String(err));
    }
  };
  return (
    <>
      <Show when={failure()}>
        <Alert word="failed">{failure()}</Alert>
      </Show>
      <Console
        state={props.state}
        onLaunch={(feature) => void attempt(() => launchWithDefaults(feature.name))}
        onTrack={(repo) => void attempt(() => trackRepo(repo))}
      />
    </>
  );
}
