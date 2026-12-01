import { lazy, Loading } from "solid-js";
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
import { Insights } from "./pages/insights.tsx";
import { Shell } from "./rail.tsx";
import Tickets from "./tickets.tsx";
import ReposPage from "./repos.tsx";
import { ConnectionBanner } from "./ui/connection-banner.tsx";

const blank = (name: string) => () => <section data-route={name} />;

const devRoutes = () => {
  const Catalogue = lazy(() => import("./catalogue.tsx"));
  return [
    {
      path: "/dev/catalogue",
      component: () => (
        <Loading>
          <Catalogue />
        </Loading>
      ),
    },
  ];
};

const routes = defineRoutes([
  ...(import.meta.env.DEV ? devRoutes() : []),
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
            <main id="main" class="content">
              <a class="back" href="/">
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
