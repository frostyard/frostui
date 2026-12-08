import { useEffect, useState } from "react";

const stateLabels = {
  waiting: "Waiting",
  running: "Running",
  done: "Done",
  failed: "Failed",
  skipped: "Skipped",
};

export type StepState = keyof typeof stateLabels;

export interface Step {
  id: string;
  label: string;
  state: StepState;
  /** Start time in milliseconds on the same clock as now, for a running step. */
  startedAt?: number;
  /** Final duration in milliseconds for a finished step. */
  elapsedMs?: number;
}

export interface StepListProps {
  label: string;
  steps: readonly Step[];
  labels?: Partial<Record<StepState, string>>;
  currentStepId?: string;
  now?: () => number;
}

/** An ordered list of app-owned steps. One timer refreshes all running steps. */
export function StepList({ label, steps, labels, currentStepId, now = Date.now }: StepListProps) {
  const ticking = steps.some((step) => step.state === "running" && step.startedAt !== undefined);
  const [time, setTime] = useState<number>();

  useEffect(() => {
    if (!ticking) return;
    const tick = () => setTime(now());
    tick();
    const timer = setInterval(tick, 1000);
    return () => clearInterval(timer);
  }, [now, ticking]);

  return (
    // biome-ignore lint/a11y/noRedundantRoles: WebKit can drop list semantics when list markers are hidden.
    <ol role="list" aria-label={label} data-slot="step-list" className="ui-step-list">
      {steps.map((step) => {
        const elapsed =
          step.state === "running"
            ? time === undefined || step.startedAt === undefined
              ? undefined
              : time - step.startedAt
            : step.elapsedMs;
        const seconds = elapsed === undefined ? undefined : Math.max(0, Math.floor(elapsed / 1000));
        return (
          <li key={step.id} data-state={step.state} aria-current={step.id === currentStepId ? "step" : undefined}>
            <span>{step.label}</span>
            <span className="ui-step-state">{labels?.[step.state] ?? stateLabels[step.state]}</span>
            {seconds !== undefined && (
              <time dateTime={`PT${seconds}S`}>
                {Math.floor(seconds / 60)}:{String(seconds % 60).padStart(2, "0")}
              </time>
            )}
          </li>
        );
      })}
    </ol>
  );
}
