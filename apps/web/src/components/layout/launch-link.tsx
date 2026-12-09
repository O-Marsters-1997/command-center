import { button } from "@cc/ui/button.tsx";
import { Icon } from "@cc/ui/icon.tsx";
import { Kbd } from "@cc/ui/kbd.tsx";

export function LaunchLink() {
  return (
    <a
      class={button()}
      href="/launch"
      data-key="c"
      data-component="button"
      data-variant="default"
    >
      <Icon name="launch" class="size-3.5" />
      <span class="max-phone:hidden">Launch a feature</span>
      <Kbd class="max-phone:hidden" aria-hidden="true">
        C
      </Kbd>
    </a>
  );
}
