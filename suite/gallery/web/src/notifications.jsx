import { Alert, Button, Toast } from "@frostyard/frostui/controls";
import { useRef, useState } from "react";

const duration = 1200;

export function NotificationsExample() {
  const host = useRef(null);
  const opener = useRef(null);
  const [actions, setActions] = useState(0);
  const [retries, setRetries] = useState(0);
  return (
    <section aria-labelledby="notifications-title">
      <h2 id="notifications-title">Notifications</h2>
      <div className="states">
        <Button id="toast-show" ref={opener} onClick={() => host.current.show({
          title: "Draft saved", description: "Available offline.", duration: 0,
          action: { label: "Undo", run: () => setActions((count) => count + 1) },
        })}>Show toast</Button>
        <Button id="toast-timed" onClick={() => host.current.show({ title: "Sync complete", duration })}>Show timed toast</Button>
      </div>
      <p id="toast-actions">Actions: {actions}</p>
      <Alert title="Offline mode" message="Changes are saved locally." />
      <Alert variant="inline" message={retries ? `Retries: ${retries}` : "Changes could not be synced."}
        retry={{ label: "Retry", run: () => setRetries((count) => count + 1) }} />
      <Toast ref={host} fallbackFocus={opener} />
    </section>
  );
}

export function checkNotificationKeys({ showNotifications, frames, monitor }) {
  const opener = () => document.getElementById("toast-show");
  const timed = () => document.getElementById("toast-timed");
  const viewport = () => document.querySelector('[data-frostui-portals] [data-slot="toast-viewport"]');
  const toast = () => viewport()?.querySelector('[data-slot="toast"]:not([data-ending-style])');
  const retry = () => document.querySelector('[data-variant="inline"] button');
  const action = () => toast()?.querySelector("button");
  const focused = (target) => document.activeElement === target();
  const pausedForDuration = () => new Promise((resolve) => setTimeout(resolve, duration + 100));

  function point(node) {
    const box = node.getBoundingClientRect();
    return `${Math.floor(box.right - 8)} ${Math.floor(box.top + 8)}`;
  }

  function paint() {
    const color = getComputedStyle(toast()).backgroundColor.match(/\d+/g).slice(0, 3)
      .map((value) => Number(value).toString(16).padStart(2, "0")).join("").toUpperCase();
    return `toast-open ${point(toast())} ${color}`;
  }

  const steps = [
    ["u", "notifications-ready", () => focused(opener) &&
      document.querySelectorAll('[data-slot="alert"] [role="alert"]').length === 2 &&
      retry()?.tagName === "BUTTON" && retry().type === "button"],
    ["Enter", paint, () => toast()?.textContent.includes("Draft saved") &&
      viewport().getAttribute("aria-live") === "polite" && focused(opener)],
    ["F6", "toast-viewport-focused", () => focused(viewport)],
    ["Tab", "toast-card-focused", () => focused(toast)],
    ["Tab", "toast-action-focused", () => focused(action) && action().textContent === "Undo"],
    ["Enter", "toast-action-ran", () => !toast() && focused(opener) && document.getElementById("toast-actions").textContent === "Actions: 1"],
    ["Tab", "toast-timer-focused", () => focused(timed)],
    ["Enter", () => `toast-timer-open ${point(toast())}`, () => toast()?.textContent.includes("Sync complete") && focused(timed)],
    ["F6", "toast-timer-viewport", () => focused(viewport)],
    ["Tab", "toast-timer-card", () => focused(toast)],
    ["Tab", "toast-dismiss-focused", () => focused(action) && action().textContent === "Dismiss"],
    ["Tab", "toast-expired", () => !toast() && focused(timed)],
    ["Tab", "alert-retry-focused", () => focused(retry)],
    ["Enter", "alert-retried", () => focused(retry) &&
      document.querySelector('[data-variant="inline"] [role="alert"]').textContent.includes("Retries: 1")],
  ];
  let next = 0;
  document.addEventListener("keydown", async (event) => {
    const step = steps[next];
    if (!event.isTrusted || (event.shiftKey ? `Shift+${event.key}` : event.key) !== step?.[0]) return;
    ++next;
    if (event.key === "u") {
      event.preventDefault();
      showNotifications();
      opener().focus();
    }
    const [, label, settle] = step;
    do { await frames(); } while (!settle() && monitor.violations.length === 0);
    if (!monitor.violations.length) monitor.report(typeof label === "function" ? label() : label);
  }, true);

  for (const [type, step, label, focus] of [
    ["pointerover", "toast-timer-viewport", "toast-hover-retained", timed],
    ["pointerout", "toast-dismiss-focused", "toast-focus-retained", toast],
  ]) {
    document.addEventListener(type, async (event) => {
      if (!event.isTrusted || steps[next]?.[1] !== step || event.target.closest('[data-slot="toast"]') !== toast() ||
          toast()?.contains(event.relatedTarget)) return;
      await pausedForDuration();
      if (!toast() || !focused(focus)) monitor.report(`invalid ${label}`);
      else if (!monitor.violations.length) monitor.report(label);
    });
  }
}
