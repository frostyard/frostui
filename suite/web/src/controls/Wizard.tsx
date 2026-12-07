import { type ReactNode, useLayoutEffect, useRef, useState } from "react";
import { Alert } from "./Alert.js";
import { Button } from "./Button.js";
import { PageHeader } from "./Card.js";
import { useDesktop } from "./DesktopProvider.js";
import { classes } from "./form-classes.js";
import type { Step } from "./StepList.js";
import { StepList } from "./StepList.js";
import { TitleBar } from "./TitleBar.js";

export type WizardDecision = { kind: "allow" } | { kind: "refuse"; reason?: string };
type WizardGuard = () => WizardDecision | Promise<WizardDecision>;
type ActionRequest = { perform: () => void; showRefusal: boolean };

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
  canAdvance?: WizardGuard;
  canCancel?: WizardGuard;
  runningReason?: string;
  onBack: () => void;
  onNext: () => void;
  onCancel: () => void;
  className?: string;
}

/** A frame that enforces app-owned navigation and window close policy. */
export function Wizard({
  windowTitle,
  steps,
  activeStepId,
  labels,
  title,
  description,
  hero,
  children,
  canAdvance,
  canCancel,
  runningReason,
  onBack,
  onNext,
  onCancel,
  className,
}: WizardProps) {
  const desktop = useDesktop();
  const running = steps.some((step) => step.state === "running");
  const [reason, setReason] = useState<string>();
  const currentRequest = useRef<ActionRequest | null>(null);
  const [action, setAction] = useState<{ request: ActionRequest; decision?: WizardDecision } | null>(null);

  // biome-ignore lint/correctness/useExhaustiveDependencies: Changing page or running state invalidates the current answer.
  useLayoutEffect(() => {
    setAction(null);
    setReason(undefined);
    return () => {
      currentRequest.current = null;
    };
  }, [activeStepId, running]);

  useLayoutEffect(
    () =>
      desktop.onCloseRequest(({ id }) => {
        if (running && desktop.isDesktop()) setReason(runningReason);
        const answer = desktop.answerClose(
          running
            ? { id, kind: "refuse", ...(runningReason === undefined ? {} : { reason: runningReason }) }
            : { id, kind: "allow" },
        );
        void answer?.catch((error) => console.error("Could not answer the desktop close request", error));
      }),
    [desktop, running, runningReason],
  );

  // Apply an answer after React commits any page or running-state change
  // made alongside it. The page's layout cleanup invalidates older requests.
  useLayoutEffect(() => {
    if (!action?.decision) return;
    const { request, decision } = action;
    if (currentRequest.current !== request) return;
    currentRequest.current = null;
    setAction(null);
    if (decision.kind === "allow") request.perform();
    else if (request.showRefusal) setReason(decision.reason);
  }, [action]);

  function blocked() {
    return running || currentRequest.current !== null;
  }

  async function ask(guard: WizardGuard | undefined, perform: () => void, showRefusal = false) {
    if (blocked()) return;
    if (showRefusal) setReason(undefined);
    if (!guard) {
      perform();
      return;
    }
    const request = { perform, showRefusal };
    currentRequest.current = request;
    setAction({ request });
    let decision: WizardDecision;
    try {
      decision = await guard();
    } catch {
      decision = { kind: "refuse" };
    }
    if (currentRequest.current === request) setAction({ request, decision });
  }

  const disabled = running || action !== null;
  return (
    <div className={classes("frostui-wizard", className)} data-slot="wizard">
      <TitleBar>{windowTitle}</TitleBar>
      <div className="frostui-wizard-body">
        <div className="frostui-wizard-rail">
          <StepList label={labels.steps} steps={steps} />
        </div>
        <div className="frostui-wizard-page">
          <div>
            <PageHeader title={title} description={description} />
            <Alert variant="inline" message={reason ?? ""} />
          </div>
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
          <Button
            disabled={disabled}
            onClick={() => {
              if (!blocked()) onBack();
            }}
          >
            {labels.back}
          </Button>
          <Button disabled={disabled} onClick={() => void ask(canAdvance, onNext, true)} variant="primary">
            {labels.next}
          </Button>
          <Button disabled={disabled} onClick={() => void ask(canCancel, onCancel)} variant="quiet">
            {labels.cancel}
          </Button>
        </div>
      </footer>
    </div>
  );
}
