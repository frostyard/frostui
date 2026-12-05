import { SettingsLayout, type SettingsPage, Switch } from "@frostyard/frostui/controls";
import { fireEvent, render, screen, within } from "@testing-library/react";
import { useState } from "react";
import { describe, expect, it } from "vitest";
import { scanAccessibility, setupControlsHarness } from "./controls-harness.js";

function Example({ initialPage }: { initialPage: string | null }) {
  const [selectedId, setSelectedId] = useState(initialPage);
  const [alerts, setAlerts] = useState(true);
  const pages: SettingsPage[] = [
    {
      id: "general",
      title: "General",
      groups: [{ id: "display", title: "Display", settings: [{ id: "theme", title: "Theme", value: "System" }] }],
    },
    {
      id: "network",
      title: "Network",
      keywords: "connectivity",
      groups: [
        {
          id: "server",
          title: "Server",
          note: "Remote access",
          settings: [
            {
              id: "proxy",
              title: "Proxy",
              subtitle: "Routes traffic securely",
              keywords: "gateway café",
              value: "HTTPS",
            },
            {
              id: "alerts",
              title: "Alerts",
              value: "Push",
              control: <Switch aria-label="Connection alerts" checked={alerts} onCheckedChange={setAlerts} />,
            },
          ],
          values: [{ label: "Host", value: "mail.example.org" }],
        },
      ],
      body: <p>Managed by your organization</p>,
    },
  ];
  return <SettingsLayout pages={pages} selectedId={selectedId} onSelectionChange={setSelectedId} />;
}

function search(query: string) {
  fireEvent.input(screen.getByRole("searchbox", { name: "Search settings" }), { target: { value: query } });
}

describe("SettingsLayout", () => {
  setupControlsHarness();

  it("a search finds a setting on another page", () => {
    render(<Example initialPage="unknown" />);
    expect(screen.getByRole("heading", { name: "General" })).toBeTruthy();
    expect(screen.queryByText("Proxy")).toBeNull();

    search("gateway https traffic proxy");

    expect(screen.getByRole("heading", { name: "Network" })).toBeTruthy();
    expect(screen.getByRole("heading", { name: "Server" })).toBeTruthy();
    expect(screen.getByText("Proxy")).toBeTruthy();
    expect(screen.getByText("Routes traffic securely")).toBeTruthy();
    expect(screen.getByText("HTTPS")).toBeTruthy();
    expect(screen.queryByText("Alerts")).toBeNull();
    expect(screen.queryByText("Theme")).toBeNull();
  });

  it("whole words only", () => {
    render(<Example initialPage={null} />);
    search("  (GaTeWaY), CAFE\u0301! ");
    expect(screen.getByText("Proxy")).toBeTruthy();

    search("gate");
    expect(screen.queryByText("Proxy"), "a fragment must not return the Proxy setting").toBeNull();
    expect(screen.getByRole("status").textContent).toBe("No setting matches");
  });

  it("no result shows the empty state", () => {
    render(<Example initialPage="general" />);
    search("unknown");
    expect(within(screen.getByRole("status")).getByText("No setting matches")).toBeTruthy();
    expect(screen.queryByRole("heading")).toBeNull();
  });

  it("requires every query word", () => {
    render(<Example initialPage="general" />);
    search("proxy");
    expect(screen.getByText("Proxy")).toBeTruthy();

    search("proxy unavailable");
    expect(screen.queryByText("Proxy"), "a match for one word cannot satisfy a multiword query").toBeNull();
    expect(screen.getByRole("status").textContent).toBe("No setting matches");
  });

  it("restores the selected page for a whitespace-only query", () => {
    render(<Example initialPage="network" />);
    search("theme");
    expect(screen.getByRole("heading", { level: 1, name: "General" })).toBeTruthy();

    search("   ");
    expect(screen.getByRole("status").textContent, "whitespace must not leave search active").toBe("");
    expect(screen.getByRole("heading", { level: 1, name: "Network" })).toBeTruthy();
    expect(screen.queryByRole("heading", { name: "General" })).toBeNull();
    expect(screen.getByRole("button", { name: "Network", current: true })).toBeTruthy();
  });

  it("keeps pages, groups and rows in their original order when several match", () => {
    const rows = (...titles: string[]) => titles.map((title) => ({ id: title, title, keywords: "sync" }));
    const pages: SettingsPage[] = [
      {
        id: "zulu",
        title: "Zulu",
        groups: [
          { id: "remote", title: "Remote", settings: rows("Row Zebra", "Row Apple") },
          { id: "local", title: "Local", settings: rows("Row Plum") },
        ],
      },
      {
        id: "alpha",
        title: "Alpha",
        groups: [{ id: "default", title: "Default", settings: rows("Row Pear") }],
      },
    ];
    render(<SettingsLayout pages={pages} selectedId="alpha" onSelectionChange={() => {}} />);

    search("sync");
    expect(
      screen.getAllByRole("heading").map((heading) => heading.textContent),
      "matching pages and groups retain their supplied order",
    ).toEqual(["Zulu", "Remote", "Local", "Alpha", "Default"]);
    expect(
      screen.getAllByText(/^Row /).map((row) => row.textContent),
      "matching rows retain their supplied order",
    ).toEqual(["Row Zebra", "Row Apple", "Row Plum", "Row Pear"]);
  });

  it("searches a value even when a control is supplied", () => {
    render(<Example initialPage="general" />);
    search("push");

    expect(screen.queryByText("Alerts"), "a supplied control must not hide its value from search").toBeTruthy();
    expect(screen.getByRole("switch", { name: "Connection alerts" })).toBeTruthy();
  });

  it("matches page and group metadata and filters definition pairs", () => {
    render(<Example initialPage="general" />);
    for (const query of ["network", "connectivity"]) {
      search(query);
      expect(screen.getByText("Managed by your organization")).toBeTruthy();
      expect(screen.getByText("Alerts")).toBeTruthy();
    }

    for (const query of ["server", "remote access"]) {
      search(query);
      expect(screen.getByText("Remote access")).toBeTruthy();
      expect(screen.getByText("Alerts")).toBeTruthy();
      expect(screen.queryByText("Managed by your organization")).toBeNull();
    }

    search("example HOST");
    expect(screen.getByText("mail.example.org")).toBeTruthy();
    expect(screen.queryByText("Proxy")).toBeNull();
  });

  it("keeps the selected page and caller-owned settings on clear", () => {
    render(<Example initialPage="general" />);
    const pages = screen.getByRole("navigation", { name: "Settings sections" });
    const network = within(pages).getByRole("button", { name: "Network" });
    fireEvent.click(network);
    expect(network.getAttribute("aria-current")).toBe("true");

    fireEvent.click(screen.getByRole("switch", { name: "Connection alerts", checked: true }));
    search("theme");
    expect(screen.getByText("Theme")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Clear search" }));

    const input = screen.getByRole("searchbox", { name: "Search settings" });
    expect(document.activeElement).toBe(input);
    expect((input as HTMLInputElement).value).toBe("");
    expect(screen.getByRole("heading", { name: "Network" })).toBeTruthy();
    expect(screen.getByRole("switch", { name: "Connection alerts", checked: false })).toBeTruthy();

    search("missing");
    fireEvent.click(within(pages).getByRole("button", { name: "General" }));
    expect((input as HTMLInputElement).value).toBe("");
    expect(screen.getByRole("heading", { name: "General" })).toBeTruthy();
  });

  it("exposes named search and page navigation", async () => {
    render(<Example initialPage="general" />);
    search("missing");
    expect((await scanAccessibility()).violations).toEqual([]);
  });
});
