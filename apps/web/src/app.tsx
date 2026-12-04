import { createRouter, defineRoutes, type RouterHistory } from "@solidjs/router";
import { onSettled, Show } from "solid-js";
import Activity from "./routes/activity/page.tsx";
import Session from "./routes/session/page.tsx";
import { ChangesPage } from "./routes/changes/page.tsx";
import { FactoryPage } from "./routes/factory/page.tsx";
import { HomePage } from "./routes/home/page.tsx";
import { notice, watchOnline } from "./primitives/connection.ts";
import { initKeys } from "./primitives/keys.ts";
import { FeaturePage } from "./routes/feature/page.tsx";
import LaunchPage from "./routes/launch/page.tsx";
import { Insights } from "./routes/insights/page.tsx";
import { backLink, pageContent } from "./lib/page-styles.ts";
import { Shell } from "./components/layout/rail.tsx";
import Tickets from "./routes/tickets/page.tsx";
import ReposPage from "./routes/repos/page.tsx";
import { Alert } from "@cc/ui/alert.tsx";

const blank = (name: string) => () => <section data-route={name} />;

const routes = defineRoutes([
  { path: "/", component: HomePage },
  { path: "/tickets", component: Tickets },
  { path: "/factory", component: FactoryPage },
  { path: "/f/:feature", component: () => <FeaturePage mode="board" /> },
  { path: "/f/:feature/graph", component: () => <FeaturePage mode="graph" /> },
  { path: "/f/:feature/launch", component: LaunchPage },
  { path: "/launch", component: LaunchPage },
  { path: "/build", component: blank("build") },
  { path: "/s/:owner/:name/:n", component: Session },
  { path: "/s/:owner/:name/:n/changes", component: ChangesPage },
  { path: "/activity", component: Activity },
  { path: "/insights", component: Insights },
  { path: "/ticket/:ticket/log", component: blank("log") },
  { path: "/repos", component: ReposPage },
  { path: "/repos/:owner/:name", component: blank("repo") },
]);

export function createApp(history?: RouterHistory) {
  const Router = createRouter(history ? { routes, history } : { routes });
  return () => {
    onSettled(() => {
      initKeys();
      return watchOnline();
    });
    return (
      <Router>
        {(props) => (
          <Shell>
            <main id="main" class={pageContent}>
              <a class={backLink} href="/">
                ‹ Sections
              </a>
              <Show when={notice()}>{(n) => <Alert word={n().word}>{n().text}</Alert>}</Show>
              {props.children}
            </main>
          </Shell>
        )}
      </Router>
    );
  };
}
