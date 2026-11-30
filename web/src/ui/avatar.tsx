export function Avatar(props: { initial: string; hue?: number }) {
  return (
    <span class="avatar" data-hue={props.hue} aria-hidden="true">
      {props.initial}
    </span>
  );
}
