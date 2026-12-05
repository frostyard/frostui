import { SettingsLayout, Switch } from "@frostyard/frostui/controls";
import { useState } from "react";

export function SettingsExample() {
  const [selectedId, setSelectedId] = useState("general");
  const [sync, setSync] = useState(true);
  const pages = [
    {
      id: "general",
      title: "General",
      groups: [{
        id: "behavior",
        title: "Behavior",
        settings: [
          {
            id: "sync",
            title: "Background sync",
            subtitle: "Keep your changes up to date",
            keywords: "automatic",
            control: <Switch aria-label="Background sync" checked={sync} onCheckedChange={setSync} />,
          },
          { id: "theme", title: "Color scheme", value: "System" },
        ],
      }],
    },
    {
      id: "network",
      title: "Network",
      groups: [{
        id: "connection",
        title: "Connection",
        note: "How this device connects",
        settings: [
          { id: "proxy", title: "Proxy", subtitle: "Route outgoing requests", value: "Automatic" },
          { id: "timeout", title: "Request timeout", value: "30 seconds" },
        ],
      }],
    },
  ];

  return (
    <section id="settings-example" aria-label="Settings layout">
      <SettingsLayout pages={pages} selectedId={selectedId} onSelectionChange={setSelectedId} />
    </section>
  );
}

export function checkSettingsKeys({ showSettings, frames, monitor }) {
  const scene = () => document.getElementById("settings-example");
  const search = () => scene()?.querySelector("input[type=search]");
  const content = () => scene()?.querySelector("[data-slot=settings-content]");
  const heading = () => content()?.querySelector("h1")?.textContent;
  const currentPage = () => scene()?.querySelector("nav [aria-current=true]")?.textContent;
  const focused = (element) => document.activeElement === element && element?.matches(":focus-visible");
  const report = (valid, stage) => monitor.report(valid ? stage : `invalid ${stage}`);

  document.addEventListener("keydown", async (event) => {
    if (!event.isTrusted) return;
    if (event.key === "F1") {
      event.preventDefault();
      if (!scene()) {
        showSettings();
        search()?.focus();
        await frames();
        report(focused(search()) && currentPage() === "General" && heading() === "General", "settings-ready");
        return;
      }

      await frames();
      const query = search()?.value;
      if (focused(search()) && query === "SYNC") {
        report(heading() === "General" && content()?.textContent.includes("Background sync") &&
          !content()?.textContent.includes("Color scheme"), "settings-results");
      } else if (focused(search()) && query === "SYN") {
        report(!heading() && content()?.querySelector("[role=status]")?.textContent === "No setting matches", "settings-empty");
      } else {
        monitor.report(`invalid settings search: value=${JSON.stringify(query)}, focus=${document.activeElement?.outerHTML}`);
      }
    } else if (scene() && event.key === "Enter") {
      const target = document.activeElement;
      if (target?.getAttribute("aria-label") === "Network") {
        await frames();
        report(focused(target) && currentPage() === "Network" && heading() === "Network", "settings-page");
      } else if (target?.getAttribute("aria-label") === "Clear search") {
        await frames();
        report(focused(search()) && !search()?.value && currentPage() === "Network" && heading() === "Network", "settings-cleared");
      }
    }
  });
}
