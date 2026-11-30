const paths = {
  chev: "m9 6 6 6-6 6",
  x: "M6 6l12 12M18 6 6 18",
};

export function Icon(props: { name: keyof typeof paths }) {
  return (
    <svg class="icon" viewBox="0 0 24 24" aria-hidden="true">
      <path d={paths[props.name]} />
    </svg>
  );
}
