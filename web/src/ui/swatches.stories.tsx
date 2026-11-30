import { Swatches } from "./swatches.tsx";

export default { title: "Swatches", component: Swatches };

export const Chosen = () => <Swatches hues={[1, 2, 3]} checked={2} />;
