export function Avatar(props: { initial: string; hue?: 1 | 2 | 3 }) {
  return (
    <span class="avatar" data-hue={props.hue} aria-hidden="true">
      {props.initial}
    </span>
  );
}
