import { Button } from "@cc/ui/button.tsx";
import { previewing, togglePreview } from "../../api/client.ts";

export function PreviewToggle() {
  const on = previewing();
  return (
    <Button small variant={on ? "primary" : "default"} class="fixed right-3 bottom-3 z-50" onClick={togglePreview}>
      {on ? "Preview data: on" : "Preview data: off"}
    </Button>
  );
}
