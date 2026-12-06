import type { ReactNode } from "react";
import { Button } from "./Button.js";
import { PageHeader } from "./Card.js";
import { classes } from "./form-classes.js";
import type { Step } from "./StepList.js";
import { StepList } from "./StepList.js";
import { TitleBar } from "./TitleBar.js";

export interface WizardProps {
  windowTitle: ReactNode;
  steps: readonly Step[];
  activeStepId: string;
  labels: {
    steps: string;
    progress: string;
    back: string;
    next: string;
    cancel: string;
  };
  title: ReactNode;
  description?: ReactNode;
  hero?: ReactNode;
  children: ReactNode;
  onBack: () => void;
  onNext: () => void;
  onCancel: () => void;
  className?: string;
}

/** A frame for an app-owned active page, step states and actions. */
export function Wizard({
  windowTitle,
  steps,
  activeStepId,
  labels,
  title,
  description,
  hero,
  children,
  onBack,
  onNext,
  onCancel,
  className,
}: WizardProps) {
  return (
    <div className={classes("frostui-wizard", className)} data-slot="wizard">
      <TitleBar>{windowTitle}</TitleBar>
      <div className="frostui-wizard-body">
        <div className="frostui-wizard-rail">
          <StepList label={labels.steps} steps={steps} />
        </div>
        <div className="frostui-wizard-page">
          <PageHeader title={title} description={description} />
          {hero != null && (
            <div className="frostui-wizard-hero" data-slot="wizard-hero">
              {hero}
            </div>
          )}
          {children}
        </div>
      </div>
      <footer className="frostui-wizard-footer" data-slot="wizard-footer">
        {/* biome-ignore lint/a11y/noRedundantRoles: WebKit can drop list semantics when list markers are hidden. */}
        <ol role="list" aria-label={labels.progress} className="frostui-wizard-dots">
          {steps.map(({ id, label }) => (
            <li key={id} aria-current={id === activeStepId ? "step" : undefined}>
              <span className="sr-only">{label}</span>
            </li>
          ))}
        </ol>
        <div className="frostui-wizard-actions">
          <Button onClick={onBack}>{labels.back}</Button>
          <Button onClick={onNext} variant="primary">
            {labels.next}
          </Button>
          <Button onClick={onCancel} variant="quiet">
            {labels.cancel}
          </Button>
        </div>
      </footer>
    </div>
  );
}
