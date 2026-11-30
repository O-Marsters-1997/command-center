import { createSignal } from "solid-js";
import { Button } from "./button.tsx";
import { Dialog } from "./dialog.tsx";

export default { title: "Dialog", component: Dialog };

export const Modal = () => {
  const [open, setOpen] = createSignal(false);
  return (
    <>
      <Button onClick={() => setOpen(true)}>Open dialog</Button>
      <Dialog open={open()} title="Kill session" onClose={() => setOpen(false)}>
        <p>This stops the agent and keeps the worktree.</p>
        <Button variant="danger" onClick={() => setOpen(false)}>
          Kill
        </Button>
      </Dialog>
    </>
  );
};
