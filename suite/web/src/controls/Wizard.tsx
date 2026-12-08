import { type ReactNode, useLayoutEffect, useRef, useState } from "react";
import { Alert } from "./Alert.js";
import { Button } from "./Button.js";
import { PageHeader } from "./Card.js";
import { useDesktop } from "./DesktopProvider.js";
import { classes } from "./form-classes.js";
import { type Step, StepList, type StepState } from "./StepList.js";
import { TitleBar } from "./TitleBar.js";

export type WizardDecision = { kind: "allow" } | { kind: "refuse"; reason?: string };
type WizardGuard = () => WizardDecision | Promise<WizardDecision>;
type ActionRequest = { perform: () => void; showRefusal: boolean; customActionId: string | undefined };

export interface WizardAction {
  id: string;
  label: string;
  onSelect: () => void;
  guard?: WizardGuard;
  disabled?: boolean;
}

interface WizardLabels {
  steps: string;
  progress: string;
  stepStates?: Partial<Record<StepState, string>>;
}

interface WizardFrameProps {
  windowTitle: ReactNode;
  steps: readonly Step[];
  activeStepId: string;
  focusActionId?: string;
  title: ReactNode;
  description?: ReactNode;
  hero?: ReactNode;
  children: ReactNode;
  runningReason?: string;
  className?: string;
}

interface DefaultFooterProps {
  actions?: undefined;
  labels: WizardLabels & { back: string; next: string; cancel: string };
  canAdvance?: WizardGuard;
  canCancel?: WizardGuard;
  onBack: () => void;
  onNext: () => void;
  onCancel: () => void;
}

interface CustomFooterProps {
  actions: readonly WizardAction[];
  labels: WizardLabels;
  canAdvance?: never;
  canCancel?: never;
  onBack?: never;
  onNext?: never;
  onCancel?: never;
}

export type WizardProps = WizardFrameProps & (DefaultFooterProps | CustomFooterProps);

/** A frame that enforces app-owned navigation and window close policy. */
export function Wizard({
  windowTitle,
  steps,
  activeStepId,
  focusActionId,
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
  actions,
  className,
}: WizardProps) {
  const desktop = useDesktop();
  const running = steps.some((step) => step.state === "running");
  const [reason, setReason] = useState<string>();
  const currentRequest = useRef<ActionRequest | null>(null);
  const [action, setAction] = useState<{ request: ActionRequest; decision?: WizardDecision } | null>(null);
  const previousStep = useRef(activeStepId);
  const heading = useRef<HTMLHeadingElement>(null);
  const footer = useRef<HTMLDivElement>(null);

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
    if (request.customActionId !== undefined) {
      const current = actions?.find(({ id }) => id === request.customActionId);
      if (!current || current.disabled) return;
    }
    if (decision.kind === "allow") request.perform();
    else if (request.showRefusal) setReason(decision.reason);
  }, [action, actions]);

  useLayoutEffect(() => {
    if (previousStep.current === activeStepId) return;
    // A page change invalidates the request. Wait for the unlocked buttons
    // to commit before deciding whether the app's focus target is enabled.
    if (!running && action !== null) return;
    previousStep.current = activeStepId;
    const target =
      focusActionId === undefined
        ? undefined
        : Array.from(footer.current?.querySelectorAll("button") ?? []).find(
            (button) => button.dataset.actionId === focusActionId && !button.disabled,
          );
    (target ?? heading.current)?.focus();
  }, [activeStepId, action, focusActionId, running]);

  async function ask({ id, guard, onSelect, disabled }: WizardAction) {
    if (running || disabled || currentRequest.current !== null) return;
    const custom = actions !== undefined;
    const showRefusal = custom || id === "next";
    if (showRefusal) setReason(undefined);
    if (!guard) {
      onSelect();
      return;
    }
    const request = { perform: onSelect, showRefusal, customActionId: custom ? id : undefined };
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
  const footerActions: readonly WizardAction[] = actions ?? [
    { id: "back", label: labels.back, onSelect: onBack },
    { id: "next", label: labels.next, onSelect: onNext, ...(canAdvance && { guard: canAdvance }) },
    { id: "cancel", label: labels.cancel, onSelect: onCancel, ...(canCancel && { guard: canCancel }) },
  ];
  return (
    <div className={classes("frostui-wizard", className)} data-slot="wizard">
      <TitleBar>{windowTitle}</TitleBar>
      <div className="frostui-wizard-body">
        <div className="frostui-wizard-rail">
          <StepList
            label={labels.steps}
            steps={steps}
            currentStepId={activeStepId}
            {...(labels.stepStates && { labels: labels.stepStates })}
          />
        </div>
        <div className="frostui-wizard-page">
          <div>
            <PageHeader title={title} description={description} headingProps={{ ref: heading, tabIndex: -1 }} />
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
            <li key={id} data-current={id === activeStepId ? "" : undefined}>
              <span className="sr-only">{label}</span>
            </li>
          ))}
        </ol>
        <div className="frostui-wizard-actions" ref={footer}>
          {footerActions.map((footerAction) => {
            const { id, label, disabled: unavailable } = footerAction;
            return (
              <Button
                key={id}
                data-action-id={id}
                disabled={disabled || unavailable === true}
                variant={actions ? "default" : id === "next" ? "primary" : id === "cancel" ? "quiet" : "default"}
                onClick={() => void ask(footerAction)}
              >
                {label}
              </Button>
            );
          })}
        </div>
      </footer>
    </div>
  );
}
