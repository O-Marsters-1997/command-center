import { createSignal, type Accessor } from "solid-js";

export function persisted<T>(
  key: string,
  fallback: Exclude<T, Function>,
): [Accessor<Exclude<T, Function>>, (value: Exclude<T, Function>) => void] {
  let initial = fallback;
  try {
    const raw = localStorage.getItem(key);
    if (raw !== null) initial = JSON.parse(raw) as Exclude<T, Function>;
  } catch {
    initial = fallback;
  }
  const [value, setValue] = createSignal<T>(initial);
  return [
    value as Accessor<Exclude<T, Function>>,
    (next) => {
      setValue(() => next);
      try {
        localStorage.setItem(key, JSON.stringify(next));
      } catch {
        return;
      }
    },
  ];
}
