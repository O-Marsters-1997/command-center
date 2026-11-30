import { Rightbar } from "./rightbar.tsx";

export default { title: "Rightbar", component: Rightbar };

export const DetailsAndActivity = () => (
  <Rightbar
    inProgress={2}
    details={
      <dl class="stack-props">
        <dt>Tickets</dt>
        <dd>4</dd>
      </dl>
    }
    activity={<p class="m-0 text-muted">Nothing in progress</p>}
  />
);
