import {
  Button,
  Card,
  Collapsible,
  CommandRow,
  KeyValues,
  PageHeader,
  SectionHeader,
  SwitchRow,
} from "@frostyard/frostui/controls";

const project = [
  { label: "Repository", value: "frostui" },
  { label: "Branch", value: "suite-cards-and-rows" },
  { label: "Owner", value: "Shared controls" },
];

export function CardsRowsExample() {
  return (
    <section aria-label="Cards and rows" id="cards-and-rows">
      <PageHeader title="Cards and rows" actions={<Button variant="primary">Save changes</Button>} />
      <div className="cards-rows-grid">
        <div className="cards-rows-stack">
          <Card
            title="Project"
            description="The shared web look"
            actions={<Button variant="quiet">Edit</Button>}
            footer="Changed a moment ago"
            size="sm"
          >
            <KeyValues items={project} />
          </Card>
          <div className="cards-rows-pair">
            <Collapsible label="Developer options" disabled>
              <p>Unavailable in this build.</p>
            </Collapsible>
            <CommandRow label="Clear downloads" disabled />
          </div>
        </div>
        <div className="cards-rows-stack">
          <SectionHeader title="Behavior" />
          <SwitchRow label="Notifications" defaultChecked />
          <div className="cards-rows-pair">
            <SwitchRow label="Compact view" />
            <SwitchRow label="Offline mode" disabled />
          </div>
          <Collapsible label="Advanced">
            <Button variant="primary">Clear cache</Button>
          </Collapsible>
          <CommandRow label="Open logs" shortcut="Ctrl L" />
        </div>
      </div>
    </section>
  );
}

function backgroundColor(element) {
  const parts = getComputedStyle(element).backgroundColor.match(/\d+/g)?.slice(0, 3).map(Number) ?? [];
  return parts.map((value) => value.toString(16).padStart(2, "0")).join("").toUpperCase();
}

/**
 * Real-window proof for the cards and rows view. `r` renders the scene and
 * checks the switch's role and label; the switch and disclosure report on
 * their own clicks, so the live gate's trusted Enter and Space activation is
 * what is verified.
 */
export function checkCardsRowsKeys({ showCardsRows, frames, monitor }) {
  const scene = () => document.getElementById("cards-and-rows");
  const trigger = () =>
    [...(scene()?.querySelectorAll("[data-slot=collapsible-trigger]") ?? [])].find((element) => !element.disabled);
  const panel = () => trigger()?.closest("[data-slot=collapsible]")?.querySelector("[data-slot=collapsible-panel]");
  const focused = (element) => element === document.activeElement && element?.matches(":focus-visible");
  const indicator = () => trigger()?.querySelector("[data-slot=collapsible-indicator]");
  const rotate = () => getComputedStyle(indicator()).rotate;
  const settledRotate = async (wanted) => {
    for (let frame = 0; frame < 120; frame += 1) {
      if (monitor.violations.length) return false;
      if (wanted(rotate())) return true;
      await frames();
    }
    return wanted(rotate());
  };

  const watchScene = () => {
    const control = scene()?.querySelector("[data-slot=switch-row] [data-slot=switch]");
    control?.addEventListener("click", async () => {
      await frames();
      const checked = control.getAttribute("aria-checked");
      if (checked !== "false") {
        monitor.report("invalid switch state update");
        return;
      }
      monitor.report("switch-off");
    });
    trigger()?.addEventListener("click", async () => {
      await frames();
      const expanded = trigger().getAttribute("aria-expanded");
      if (expanded === "true") {
        if (panel().hasAttribute("hidden") || !(await settledRotate((value) => value === "90deg"))) {
          monitor.report("invalid open panel or indicator state");
          return;
        }
        const action = panel().querySelector("[data-slot=button]");
        const box = action.getBoundingClientRect();
        monitor.report(
          `collapsible-open ${Math.floor(box.left + 6)} ${Math.floor(box.top + box.height / 2)} ${backgroundColor(action)}`,
        );
        return;
      }
      if (
        expanded !== "false" ||
        !panel().hasAttribute("hidden") ||
        !(await settledRotate((value) => value !== "90deg"))
      ) {
        monitor.report("invalid closed panel or indicator state");
        return;
      }
      monitor.report("collapsible-closed");
    });
  };

  document.addEventListener("keydown", async (event) => {
    if (!event.isTrusted) return;
    if (event.key === "r") {
      event.preventDefault();
      showCardsRows();
      watchScene();
      const control = scene().querySelector("[data-slot=switch-row] [data-slot=switch]");
      control.focus();
      await frames();
      const labelId = control.getAttribute("aria-labelledby");
      const label = labelId ? document.getElementById(labelId)?.textContent : null;
      const disabledTrigger = [...scene().querySelectorAll("[data-slot=collapsible-trigger]")].find((element) =>
        element.textContent.includes("Developer options"),
      );
      const disabledCommand = [...scene().querySelectorAll("[data-slot=command-row]")].find((element) =>
        element.textContent.includes("Clear downloads"),
      );
      const inside = (element) => {
        const box = element?.getBoundingClientRect();
        return Boolean(box && box.width > 0 && box.height > 0 && box.top >= 0 && box.left >= 0 && box.bottom <= innerHeight && box.right <= innerWidth);
      };
      if (
        control.getAttribute("role") !== "switch" ||
        label !== "Notifications" ||
        control.getAttribute("aria-checked") !== "true" ||
        trigger().getAttribute("aria-expanded") !== "false" ||
        !panel().hasAttribute("hidden")
      ) {
        monitor.report("invalid cards and rows state");
        return;
      }
      if (
        !disabledTrigger?.disabled ||
        !disabledCommand?.disabled ||
        !disabledTrigger.matches(":disabled") ||
        !disabledCommand.matches(":disabled") ||
        !inside(disabledTrigger) ||
        !inside(disabledCommand)
      ) {
        monitor.report("invalid disabled fixtures");
        return;
      }
      const save = scene().querySelector("[data-slot=page-header-actions] [data-slot=button]");
      const box = save.getBoundingClientRect();
      monitor.report(
        `cards-and-rows-ready ${Math.floor(box.left + 6)} ${Math.floor(box.top + box.height / 2)} ${backgroundColor(save)}`,
      );
    } else if (scene() && event.code === "Tab") {
      const before = document.activeElement;
      const control = scene().querySelector("[data-slot=switch-row] [data-slot=switch]");
      const compact = scene().querySelectorAll("[data-slot=switch-row] [data-slot=switch]")[1];
      await frames();
      if (before === control) {
        monitor.report(focused(compact) ? "switch-tab" : "invalid switch tab path");
        return;
      }
      if (before === compact) {
        if (!focused(trigger()) || trigger().getAttribute("aria-expanded") !== "false" || !panel().hasAttribute("hidden")) {
          monitor.report("invalid collapsible focus or state");
          return;
        }
        monitor.report("collapsible-ready");
        return;
      }
      if (before === trigger()) {
        const command = [...scene().querySelectorAll("[data-slot=command-row]")].find((element) => !element.disabled);
        monitor.report(focused(command) ? "command-focused" : "invalid command focus path");
      }
    }
  });
}
