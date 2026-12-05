import { useId } from "react";

const stateLayout = "flex min-w-0 flex-col items-center gap-ui-pad-x p-ui-pad-x text-center text-balance";

export interface EmptyProps {
  title: string;
  description?: string;
}

/** A centered explanation for a view with no content. */
export function Empty({ title, description }: EmptyProps) {
  return (
    <div data-slot="empty" className={stateLayout}>
      <div className="font-semibold text-ui-foreground">{title}</div>
      {description && <p className="m-0 text-list-preview text-ui-muted">{description}</p>}
    </div>
  );
}

/** A standalone status with an optional caller-supplied name. */
export function Spinner({ label = "Loading" }: { label?: string }) {
  return (
    <span role="status" aria-label={label} data-slot="spinner" className="inline-flex align-middle text-ui-primary">
      <SpinnerMark />
    </span>
  );
}

function SpinnerMark() {
  return (
    <span
      aria-hidden="true"
      className="inline-block size-ui-pad-x shrink-0 rounded-full border border-current border-e-transparent motion-safe:animate-spin"
    />
  );
}

export interface LoadingProps {
  label?: string;
  /** Use a decorative placeholder instead of the spinner. */
  skeleton?: boolean;
}

/** An announced loading state with a visible label. */
export function Loading({ label = "Loading", skeleton = false }: LoadingProps) {
  return (
    <div
      role="status"
      aria-atomic="true"
      data-slot="loading"
      className="flex flex-wrap items-center gap-ui-pad-x p-ui-pad-x text-ui-foreground"
    >
      {skeleton ? (
        <div
          data-slot="skeleton"
          aria-hidden="true"
          className="h-ui-pad-x w-full rounded-ui-control bg-ui-hover motion-safe:animate-pulse"
        />
      ) : (
        <span className="inline-flex text-ui-primary">
          <SpinnerMark />
        </span>
      )}
      <span>{label}</span>
    </div>
  );
}

export type ProblemProps = EmptyProps;

/** A named problem state announced as an alert. */
export function Problem({ title, description }: ProblemProps) {
  const titleId = useId();
  const descriptionId = useId();
  return (
    <div
      role="alert"
      aria-atomic="true"
      aria-labelledby={titleId}
      aria-describedby={description ? descriptionId : undefined}
      data-slot="problem"
      className={stateLayout}
    >
      <div id={titleId} className="font-semibold text-ui-destructive">
        {title}
      </div>
      {description && (
        <p id={descriptionId} className="m-0 text-list-preview text-ui-muted">
          {description}
        </p>
      )}
    </div>
  );
}
