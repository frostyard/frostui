import { useChrome, Wizard } from "@frostyard/frostui/controls";
import { useEffect } from "react";

const steps = [{ id: "details", label: "Details", state: "waiting" }];
const labels = { steps: "Setup steps", progress: "Page progress", back: "Back", next: "Next", cancel: "Cancel" };
const noop = () => {};

export function WizardFrameExample({ running = false } = {}) {
  return (
    <Wizard windowTitle="Setup" title="Details" steps={running ? [{ ...steps[0], state: "running" }] : steps}
      activeStepId="details" runningReason="Applying device settings."
      labels={labels} onBack={noop} onNext={noop} onCancel={noop}>
      <label htmlFor="wizard-device">Device name</label>
      <input id="wizard-device" />
    </Wizard>
  );
}

export function WizardCloseProbe({ monitor }) {
  const chrome = useChrome();
  useEffect(() => {
    if (chrome.platform === "browser") return;
    const button = document.querySelector('[data-window-button="close"]');
    if (!button) {
      monitor.report("invalid wizard: native title bar has no Close button");
      return;
    }
    const box = button.getBoundingClientRect();
    monitor.report(`wizard-close-ready ${Math.floor(box.x + box.width / 2)} ${Math.floor(box.y + box.height / 2)}`);
    function checkReason(event) {
      if (!event.isTrusted || event.key !== "F8") return;
      const alert = document.querySelector('[data-slot="wizard"] [role="alert"]');
      const text = alert?.getClientRects().length ? alert.textContent.trim() : "";
      monitor.report(`wizard-reason ${text}`);
    }
    document.addEventListener("keydown", checkReason);
    return () => document.removeEventListener("keydown", checkReason);
  }, [chrome, monitor]);
  return <WizardFrameExample running />;
}

export function checkWizardFrameKeys({ showWizardFrame, frames, monitor }) {
  const order = [
    [false, "wizard-device", "wizard-input"],
    [false, "Back", "wizard-back"],
    [false, "Next", "wizard-next"],
    [false, "Cancel", "wizard-cancel"],
    [true, "Next", "wizard-reverse-next"],
    [true, "Back", "wizard-reverse-back"],
  ];
  async function openFixture(event) {
    if (!event.isTrusted || event.key !== "x") return;
    document.removeEventListener("keydown", openFixture);
    document.activeElement?.blur();
    showWizardFrame();
    await frames();
    monitor.report("wizard-frame-ready");

    let index = 0;
    async function checkTab(event) {
      // GTK can report reverse Tab using the ISO_Left_Tab keysym.
      if (!event.isTrusted || (event.code !== "Tab" && event.key !== "Tab")) return;
      const [shift, expected, stage] = order[index++];
      if (index === order.length) document.removeEventListener("keydown", checkTab);
      const directionMatches = event.shiftKey === shift;
      // Let WebKit perform the default Tab action before inspecting focus.
      await frames();
      const active = document.activeElement;
      const style = getComputedStyle(active);
      const isInput = active instanceof HTMLInputElement;
      const target = isInput ? active.id : active.closest('[data-slot="wizard-footer"]') && active.textContent.trim();
      const visible = active.matches(":focus-visible") &&
        (isInput || (style.outlineStyle === "solid" && parseFloat(style.outlineWidth) >= 2));
      monitor.report(directionMatches && target === expected && visible
        ? stage
        : `invalid ${stage}: expected visible focus on ${expected}, saw ${target}`);
    }
    document.addEventListener("keydown", checkTab);
  }
  document.addEventListener("keydown", openFixture);
}
