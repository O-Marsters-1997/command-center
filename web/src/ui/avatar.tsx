export function Avatar(props: { initial: string; hue?: number | undefined; title?: string }) {
  return (
    <span class="avatar" data-hue={props.hue} title={props.title} aria-hidden="true">
      {props.initial}
    </span>
  );
}
