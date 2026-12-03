import { createRouter, defineRoutes, type RouterHistory } from "@solidjs/router";
import { onSettled } from "solid-js";
import Activity from "./activity.tsx";
import Session from "./session.tsx";
import { ChangesPage } from "./changes-page.tsx";
import { FactoryPage } from "./factory.tsx";
import { HomePage } from "./home.tsx";
import { notice, watchOnline } from "./connection.ts";
import { initKeys } from "./keys.ts";
import { FeaturePage } from "./feature/page.tsx";
import LaunchPage from "./launch-page.tsx";
import { Insights } from "./insights/page.tsx";
import { backLink, pageContent } from "./page-styles.ts";
import { Shell } from "./rail.tsx";
import Tickets from "./tickets.tsx";
import ReposPage from "./repos.tsx";
import { ConnectionBanner } from "@cc/ui/connection-banner.tsx";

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
              <ConnectionBanner notice={notice()} />
              {props.children}
            </main>
          </Shell>
        )}
      </Router>
    );
  };
}
