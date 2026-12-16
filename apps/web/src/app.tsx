import { createRouter, defineRoutes, useNavigate, type RouterHistory } from "@solidjs/router";
import {
  closeSettings,
  goSettings,
  settingsPushed,
  settingsSearch,
  watchSettings,
} from "./primitives/settings-overlay.ts";
import { Overlay } from "@cc/ui/overlay.tsx";
import { onSettled, Show } from "solid-js";
import Activity from "./routes/activity/page.tsx";
import Session from "./routes/session/page.tsx";
import { FactoryPage } from "./routes/factory/page.tsx";
import { HomePage } from "./routes/home/page.tsx";
import { notice, watchOnline } from "./primitives/connection.ts";
import { initKeys } from "./primitives/keys.ts";
import { FeaturePage } from "./routes/feature/page.tsx";
import LaunchPage from "./routes/launch/page.tsx";
import PlanRoute from "./routes/plan/page.tsx";
import { Insights } from "./routes/insights/page.tsx";
import { pageContent } from "./lib/page-styles.ts";
import { Shell } from "./components/layout/rail.tsx";
import { previewing } from "./api/client.ts";
import { PreviewToggle } from "./components/layout/preview-toggle.tsx";
import Tickets from "./routes/tickets/page.tsx";
import ReposPage from "./routes/repos/page.tsx";
import RepoDetail from "./routes/repos/detail.tsx";
import WorkflowPreviewPage from "./routes/workflows/preview.tsx";
import Settings from "./routes/settings/page.tsx";
import { Alert } from "@cc/ui/alert.tsx";

const routes = defineRoutes([
  { path: "/", component: HomePage },
  { path: "/tickets", component: Tickets },
  { path: "/factory", component: FactoryPage },
  { path: "/f/:feature", component: () => <FeaturePage mode="graph" /> },
  { path: "/f/:feature/board", component: () => <FeaturePage mode="board" /> },
  { path: "/f/:feature/graph", component: () => <FeaturePage mode="graph" /> },
  { path: "/f/:feature/waves", component: () => <FeaturePage mode="waves" /> },
  {
    path: "/f/:feature/launch",
    component: () => (
      <>
        <FeaturePage mode="graph" />
        <LaunchPage />
      </>
    ),
  },
  { path: "/f/:feature/plan", component: PlanRoute },
  { path: "/launch", component: LaunchPage },
  { path: "/s/:owner/:name/:n", component: Session },
  { path: "/s/:owner/:name/:n/changes", component: () => <Session review /> },
  { path: "/activity", component: Activity },
  { path: "/insights", component: Insights },
  { path: "/settings", component: HomePage },
  { path: "/repos", component: ReposPage },
  { path: "/repos/:owner/:name", component: RepoDetail },
  { path: "/workflows/preview/:token", component: WorkflowPreviewPage },
]);

export function createApp(history?: RouterHistory) {
  const Router = createRouter(history ? { routes, history } : { routes });
  return () => {
    onSettled(() => {
      initKeys();
      const stopOnline = watchOnline();
      const stopSettings = watchSettings();
      return () => {
        stopOnline?.();
        stopSettings();
      };
    });
    return (
      <Router>
        {(props) => {
          const navigate = useNavigate();
          const open = () => settingsPushed() || props.location.pathname === "/settings";
          const search = () => (settingsPushed() ? settingsSearch() : props.location.search);
          const go = (next: string) =>
            settingsPushed() ? goSettings(next) : navigate(`/settings${next}`, { replace: true });
          const leave = () => {
            if (settingsPushed()) closeSettings();
            else if (window.history.length > 1) navigate(-1);
            else navigate("/", { replace: true });
          };
          return (
            <Shell>
              <main id="main" class={pageContent}>
                <Show when={notice()}>{(n) => <Alert word={n().word}>{n().text}</Alert>}</Show>
                {props.children}
              </main>
              <Overlay open={open()} title="Settings" onClose={leave}>
                <Settings search={search()} onGo={go} onLeave={leave} />
              </Overlay>
              {previewing() && <PreviewToggle />}
            </Shell>
          );
        }}
      </Router>
    );
  };
}
