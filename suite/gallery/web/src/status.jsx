import {
  Button, ConnectingScreen, ConnectionStatus, StatusBar, StatusBarItem, StepList,
} from "@frostyard/frostui/controls";
import { useState } from "react";

const steps = [
  { id: "prepare", label: "Prepare files", state: "done", elapsedMs: 5000 },
  { id: "transfer", label: "Transfer files", state: "running", startedAt: 0 },
  { id: "check", label: "Verify transfer", state: "waiting" },
  { id: "index", label: "Refresh index", state: "failed", elapsedMs: 2000 },
  { id: "clean", label: "Remove originals", state: "skipped" },
];
const states = ["connected", "offline", "reconnecting", "connecting"];
const now = () => 12_000;

export function StatusExample() {
  const [index, setIndex] = useState(0);
  const state = states[index];
  return (
    <section id="status-example" aria-labelledby="status-title">
      <h2 id="status-title">Status</h2>
      <div className="status-columns">
        <StepList label="Transfer steps" steps={steps} now={now} />
        <div className="status-connection">
          <Button id="status-next" onClick={() => setIndex((index + 1) % states.length)}>Next connection state</Button>
          {state === "connecting" && <ConnectingScreen description="Waiting for the remote session." />}
        </div>
      </div>
      <StatusBar label="Transfer status">
        <ConnectionStatus state={state} />
        <StatusBarItem label="Queue" value="2 pending" />
        <StatusBarItem label="Storage" value="Local" />
      </StatusBar>
      <Button id="status-reset" variant="quiet" onClick={() => setIndex(0)}>Reset example</Button>
    </section>
  );
}

export function checkStatusKeys({ showStatus, frames, monitor, focusPaint }) {
  const example = () => document.getElementById("status-example");
  const next = () => document.getElementById("status-next");
  const reset = () => document.getElementById("status-reset");
  const status = () => example()?.querySelector('[data-slot="connection-status"]');
  const visible = (element) => {
    if (!element) return false;
    const box = element.getBoundingClientRect();
    return box.width > 0 && box.height > 0 && box.top >= 0 && box.bottom <= innerHeight;
  };

  let live;
  const steps = [
    ["F3", "status-connected", () => {
      live = status();
      const list = example()?.querySelector('[data-slot="step-list"]');
      const items = example()?.querySelectorAll('[data-slot="status-bar-item"]');
      return live?.dataset.state === "connected" && live.getAttribute("role") === "status" &&
        live.textContent.trim() === "Connected" && visible(live) &&
        visible(list) && Array.from(list.children, (row) => row.dataset.state).join() ===
          "done,running,waiting,failed,skipped" && list.querySelector('[data-state="running"] time')?.textContent === "0:12" &&
        items.length === 2 && Array.from(items).every(visible);
    }],
    ["Tab", "status-next-focused", () => document.activeElement === next() &&
      next().matches(":focus-visible"), () => focusPaint(next())],
    ["Enter", "status-offline", () => status() === live && live.textContent.trim() === "Offline"],
    ["Enter", "status-reconnecting", () => status() === live && live.textContent.trim() === "Reconnecting"],
    ["Enter", "status-connecting", () => status() === live && live.textContent.trim() === "Connecting" &&
      visible(example()?.querySelector('[data-slot="connecting-screen"]'))],
    ["Tab", "status-reset-focused", () => document.activeElement === reset()],
    ["Enter", "status-reset", () => status() === live && live.textContent.trim() === "Connected"],
  ];
  let step = 0;
  document.addEventListener("keydown", async (event) => {
    if (!event.isTrusted || event.key !== steps[step]?.[0]) return;
    const [key, label, ready, paint] = steps[step++];
    if (key === "F3") {
      event.preventDefault();
      showStatus();
    }
    do { await frames(); } while (!ready() && monitor.violations.length === 0);
    if (monitor.violations.length === 0) monitor.report(paint ? `${label} ${paint()}` : label);
  }, true);
}
