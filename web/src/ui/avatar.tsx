export function Avatar(props: { initial: string; hue?: number; title?: string }) {
  return (
    <span class="avatar" data-hue={props.hue} title={props.title} aria-hidden="true">
      {props.initial}
    </span>
  );
}
