export const fieldFocus = "focus-visible:outline-solid focus-visible:outline-ui-ring focus-visible:outline-offset-0";

export const fieldSurface = `rounded-ui-control border border-ui-field bg-ui-background text-ui-foreground
  aria-invalid:border-ui-destructive data-disabled:opacity-50 disabled:opacity-50 ${fieldFocus}`;

export const textEntry = `w-full min-w-0 px-ui-pad-x text-sidebar-row placeholder:text-ui-muted ${fieldSurface}`;

export const choiceSurface = `inline-grid shrink-0 place-items-center border border-ui-field bg-ui-background
  text-ui-foreground data-checked:border-ui-primary data-checked:bg-ui-primary
  data-checked:text-ui-primary-foreground aria-invalid:border-ui-destructive data-disabled:opacity-50 ${fieldFocus}`;

export function classes(base: string, extra?: string): string {
  return extra ? `${base} ${extra}` : base;
}
