import { Progress as ProgressPrimitive } from "@base-ui/react/progress";

export interface ProgressProps {
  label: string;
  /** Null means the amount of work remaining is unknown. */
  value: number | null;
  min?: number;
  max?: number;
}

/** A labelled progress bar with an optional determinate range. */
export function Progress({ label, value, min, max }: ProgressProps) {
  return (
    <ProgressPrimitive.Root
      data-slot="progress"
      value={value}
      min={min}
      max={max}
      className="grid min-w-0 gap-ui-pad-x text-list-preview text-ui-foreground"
    >
      <div className="flex justify-between gap-ui-pad-x">
        <ProgressPrimitive.Label>{label}</ProgressPrimitive.Label>
        <ProgressPrimitive.Value />
      </div>
      <ProgressPrimitive.Track
        data-slot="progress-track"
        className="flex h-ui-pad-x w-full overflow-hidden rounded-full bg-ui-hover"
      >
        <ProgressPrimitive.Indicator
          data-slot="progress-indicator"
          className="h-full rounded-full bg-ui-primary data-indeterminate:w-1/3 motion-safe:data-indeterminate:animate-pulse"
        />
      </ProgressPrimitive.Track>
    </ProgressPrimitive.Root>
  );
}
