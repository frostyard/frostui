import { Button, ConfirmDialog } from "@frostyard/frostui/controls";
import { useEffect, useRef, useState } from "react";

export function ConfirmExample() {
  const host = useRef(null);
  const rejectWork = useRef(null);
  const chainNext = useRef(false);
  const [starts, setStarts] = useState(0);
  const [result, setResult] = useState("");
  const [queuedResult, setQueuedResult] = useState("");

  useEffect(() => {
    function fail(event) {
      if (!event.isTrusted) return;
      if (event.key === "k" && document.activeElement?.id === "confirm-opener") chainNext.current = true;
      if (event.key === "j" && rejectWork.current) {
        event.preventDefault();
        rejectWork.current(new Error("The export is in use. Try again."));
        rejectWork.current = null;
      }
    }
    document.addEventListener("keydown", fail);
    return () => document.removeEventListener("keydown", fail);
  }, []);

  async function removeExport() {
    setResult("");
    const dialog = host.current;
    const chain = chainNext.current;
    chainNext.current = false;
    const confirmed = await dialog.request({
      title: "Remove export?",
      description: "This removes the local export.",
      confirmLabel: "Remove",
      onConfirm() {
        setStarts((count) => count + 1);
        void dialog.request({
          title: "Remove draft?",
          description: "This removes the saved draft.",
          confirmLabel: "Remove draft",
          onConfirm: () => window.galleryMonitor.report("invalid queued confirmation ran"),
        }).then((value) => setQueuedResult(value ? "confirmed" : "canceled"));
        return new Promise((_, reject) => { rejectWork.current = reject; });
      },
    });
    if (chain && !confirmed) {
      const followup = await dialog.request({
        title: "Remove another export?",
        onConfirm: () => window.galleryMonitor.report("invalid followup confirmation ran"),
      });
      setResult(followup ? "followup-confirmed" : "followup-canceled");
      return;
    }
    setResult(confirmed ? "confirmed" : "canceled");
  }

  return (
    <section id="confirm-example" aria-labelledby="confirm-title" data-result={result} data-starts={starts} data-queued={queuedResult}>
      <h2 id="confirm-title">Confirmation queue</h2>
      <Button id="confirm-opener" onClick={removeExport}>Remove export</Button>
      <ConfirmDialog ref={host} />
    </section>
  );
}

export function checkConfirmKeys({ showConfirm, frames, monitor }) {
  const opener = () => document.getElementById("confirm-opener");
  const state = () => document.getElementById("confirm-example")?.dataset;
  const panel = () => document.querySelector('[data-frostui-portals] [role="alertdialog"]');
  const label = () => document.getElementById(panel()?.getAttribute("aria-labelledby"))?.textContent;
  const focused = () => panel()?.contains(document.activeElement) ? document.activeElement.textContent : undefined;
  const ready = () => label() === "Remove export?" && focused() === "Cancel";
  const canceled = () => !panel() && document.activeElement === opener() && state()?.result === "canceled";
  const busy = () => label() === "Remove export?" && state()?.starts === "1" &&
    document.activeElement === panel() && panel()?.querySelector('[role="status"]')?.textContent === "Working…" &&
    panel()?.querySelectorAll("button:disabled").length === 2;
  const failed = () => ready() && panel()?.querySelector('[role="alert"]')?.textContent === "The export is in use. Try again.";
  const paint = (name) => {
    const error = name === "confirm-error";
    const surface = error ? panel().querySelector('[role="alert"]') : panel();
    const box = surface.getBoundingClientRect();
    const style = getComputedStyle(surface);
    const color = (error ? style.borderLeftColor : style.backgroundColor).match(/\d+/g).slice(0, 3)
      .map((value) => Number(value).toString(16).padStart(2, "0")).join("").toUpperCase();
    const x = error ? Math.ceil(box.left) : Math.floor(box.left + box.width / 2);
    const y = error ? Math.floor(box.top + box.height / 2) : Math.ceil(box.top + 3);
    return `${name} ${x} ${y} ${color}`;
  };
  const chainReady = () => label() === "Remove another export?" && focused() === "Cancel";
  const chainCanceled = () => !panel() && document.activeElement === opener() &&
    state()?.result === "followup-canceled" && state()?.starts === "1";
  const steps = [
    ["c", "confirm-ready", () => document.activeElement === opener(), () => { showConfirm(); opener()?.focus(); }],
    ["Enter", () => paint("confirm-open"), ready],
    ["Enter", "confirm-enter-canceled", () => canceled() && state()?.starts === "0"],
    ["Enter", "confirm-reopened", ready],
    ["Escape", "confirm-escape-canceled", () => canceled() && state()?.starts === "0"],
    ["Enter", "confirm-for-action", ready],
    ["Tab", "confirm-action-focused", () => focused() === "Remove"],
    ["Enter", () => paint("confirm-busy"), busy],
    ["Escape", "confirm-busy-retained", busy],
    ["j", () => paint("confirm-error"), failed],
    ["Escape", "confirm-queue-advanced", () => label() === "Remove draft?" && focused() === "Cancel"],
    ["Enter", "confirm-queue-canceled", () => canceled() && state()?.queued === "canceled" && state()?.starts === "1"],
    ["k", "confirm-chain-ready", () => document.activeElement === opener()],
    ["Enter", "confirm-first-open", ready],
    ["Enter", "confirm-cancel-chain-focused", chainReady],
    ["Enter", "confirm-cancel-chain-drained", chainCanceled],
    ["k", "confirm-chain-ready", () => document.activeElement === opener()],
    ["Enter", "confirm-first-open", ready],
    ["Escape", "confirm-escape-chain-focused", chainReady],
    ["Escape", "confirm-escape-chain-drained", chainCanceled],
  ];
  let next = 0;
  let checkingHandoff = false;
  document.addEventListener("focusin", (event) => {
    if (checkingHandoff && event.target === opener()) monitor.report("confirm-chain-background-focus");
  });
  document.addEventListener("keydown", async (event) => {
    const step = steps[next];
    if (!event.isTrusted || event.key !== step?.[0]) return;
    const [key, name, settled, prepare] = step;
    next += 1;
    if (typeof name === "string") checkingHandoff = name.endsWith("-chain-focused");
    if (key === "c") {
      event.preventDefault();
      event.stopPropagation();
    }
    prepare?.();
    do { await frames(); } while (!settled() && monitor.violations.length === 0);
    if (monitor.violations.length === 0) monitor.report(typeof name === "function" ? name() : name);
  }, true);
}
