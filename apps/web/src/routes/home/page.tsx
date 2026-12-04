import { Errored, Loading } from "solid-js";
import { Skeleton } from "@cc/ui/skeleton.tsx";
import { useView } from "../../api/views.ts";
import type { Home as HomeView } from "@cc/wire/view.ts";

export function HomePage() {
  const home = useView<HomeView>(() => "/home", "target");
  return (
    <section data-route="home">
      <Errored fallback={<p role="alert">Home failed to load.</p>}>
        <Loading fallback={<Skeleton label="Loading home" />}>
          <p class="text-muted">
            Pick a session from the rail, or see <a href={home.target}>where to start</a>.
          </p>
        </Loading>
      </Errored>
    </section>
  );
}
