export function Avatar(props: { initial: string; hue?: 1 | 2 | 3; title?: string }) {
  return (
    <span class="avatar" data-hue={props.hue} title={props.title} aria-hidden="true">
      {props.initial}
    </span>
  );
}
