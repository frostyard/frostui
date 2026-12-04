import {
  Checkbox,
  ControlsProvider,
  Field,
  Input,
  RadioGroup,
  Select,
  Switch,
  TextArea,
} from "@frostyard/frostui/controls";
import { act, fireEvent, render, screen, within } from "@testing-library/react";
import { useState } from "react";
import { describe, expect, it, vi } from "vitest";
import { scanAccessibility, setupControlsHarness } from "./controls-harness.js";

const options = [
  { value: "daily", label: "Daily" },
  { value: "weekly", label: "Weekly" },
  { value: "never", label: "Never", disabled: true },
];

function Example({ error }: { error?: string }) {
  return (
    <Field label="Email address" description="Used for receipts." {...(error && { error })}>
      <Input type="email" value="wrong" readOnly />
    </Field>
  );
}

const namedOptions = [
  { value: "alpha", label: "Alpha" },
  { value: "beta", label: "Beta" },
  { value: "gamma", label: "Gamma" },
];

function NamedRadioForm({ grouped }: { grouped: boolean }) {
  const [value, setValue] = useState("gamma");
  const radio = (
    <RadioGroup
      aria-label={grouped ? undefined : "Digest frequency"}
      name="frequency"
      options={namedOptions}
      value={value}
      onValueChange={setValue}
    />
  );
  return (
    <form aria-label="Preferences">
      {grouped ? (
        <Field label="Digest frequency" group>
          {radio}
        </Field>
      ) : (
        radio
      )}
    </form>
  );
}

describe("form controls", () => {
  setupControlsHarness();

  it("Field: error is announced and linked by aria-describedby", () => {
    const view = render(<Example />);
    const input = screen.getByRole("textbox", { name: "Email address" });
    const description = screen.getByText("Used for receipts.");
    const region = view.container.querySelector('[aria-live="polite"][aria-atomic="true"]');
    expect(region?.textContent).toBe("");
    expect(input.getAttribute("aria-describedby")).toBe(description.id);
    expect(input.getAttribute("aria-invalid")).not.toBe("true");

    view.rerender(<Example error="Enter a valid email address." />);
    const error = screen.getByText("Enter a valid email address.");
    expect(error.id).toBeTruthy();
    expect(input.getAttribute("aria-describedby")?.split(/\s+/)).toEqual(
      expect.arrayContaining([description.id, error.id]),
    );
    expect(input.getAttribute("aria-invalid")).toBe("true");
    expect(region?.contains(error)).toBe(true);
    expect(view.container.querySelector("[aria-live]")).toBe(region);

    view.rerender(<Example />);
    expect(input.getAttribute("aria-invalid")).not.toBe("true");
    expect(input.getAttribute("aria-describedby")).toBe(description.id);
  });

  it("Input and TextArea are named native text controls with caller-owned values", () => {
    const onChange = vi.fn();
    render(
      <>
        <Field label="Title">
          <Input name="title" value="Original" onChange={onChange} />
        </Field>
        <Field label="Notes" description="Optional" invalid>
          <TextArea name="notes" value="First line" onChange={onChange} />
        </Field>
        <Field label="Read only setting" disabled>
          <TextArea value="Fixed" readOnly />
        </Field>
      </>,
    );
    const title = screen.getByRole<HTMLInputElement>("textbox", { name: "Title" });
    const notes = screen.getByRole<HTMLTextAreaElement>("textbox", { name: "Notes", description: "Optional" });
    expect(title.tagName).toBe("INPUT");
    expect(notes.tagName).toBe("TEXTAREA");
    expect(notes.getAttribute("aria-invalid")).toBe("true");
    expect(screen.getByRole<HTMLTextAreaElement>("textbox", { name: "Read only setting" }).disabled).toBe(true);
    for (const [element, value] of [
      [title, "New title"],
      [notes, "First line\nSecond line"],
    ] as const) {
      element.focus();
      expect(document.activeElement).toBe(element);
      fireEvent.change(element, { target: { value } });
    }
    expect(onChange).toHaveBeenCalledTimes(2);
    expect(title.value).toBe("Original");
    expect(notes.value).toBe("First line");
  });

  it("TextArea merges caller, Field description and dynamic error links", () => {
    const example = (error?: string) => (
      <>
        <p id="external-notes-help">Avoid personal details.</p>
        <Field label="Notes" description="Visible to the team." {...(error && { error })}>
          <TextArea aria-describedby="external-notes-help" />
        </Field>
      </>
    );
    const { rerender } = render(example());
    const notes = screen.getByRole("textbox", { name: "Notes" });
    expect(notes.getAttribute("aria-describedby")?.split(/\s+/).sort()).toEqual(
      ["external-notes-help", screen.getByText("Visible to the team.").id].sort(),
    );
    rerender(example("Notes are required."));
    expect(notes.getAttribute("aria-describedby")?.split(/\s+/).sort()).toEqual(
      [
        "external-notes-help",
        screen.getByText("Visible to the team.").id,
        screen.getByText("Notes are required.").id,
      ].sort(),
    );
    expect(notes.getAttribute("aria-invalid")).toBe("true");
  });

  it("Checkbox and Switch report a Space toggle without taking ownership of checked state", () => {
    const checkboxChange = vi.fn();
    const switchChange = vi.fn();
    render(
      <>
        <Field label="Notifications">
          <Checkbox checked={false} onCheckedChange={checkboxChange} />
        </Field>
        <Field label="Archive automatically">
          <Switch checked onCheckedChange={switchChange} />
        </Field>
        <Checkbox aria-label="Mixed" indeterminate />
        <Switch aria-label="Unavailable" disabled onCheckedChange={switchChange} />
      </>,
    );
    expect(screen.getByRole("checkbox", { name: "Mixed" }).getAttribute("aria-checked")).toBe("mixed");
    const disabled = screen.getByRole("switch", { name: "Unavailable" });
    expect(disabled.getAttribute("aria-disabled")).toBe("true");
    expect(disabled.tabIndex).toBe(-1);
    fireEvent.click(disabled);
    expect(switchChange).not.toHaveBeenCalled();
    const checkbox = screen.getByRole("checkbox", { name: "Notifications" });
    const toggle = screen.getByRole("switch", { name: "Archive automatically" });
    for (const control of [checkbox, toggle]) {
      control.focus();
      expect(document.activeElement).toBe(control);
      fireEvent.keyDown(control, { key: " " });
      fireEvent.keyUp(control, { key: " " });
    }
    expect(checkboxChange).toHaveBeenCalledExactlyOnceWith(true, expect.anything());
    expect(switchChange).toHaveBeenCalledExactlyOnceWith(false, expect.anything());
    expect(checkbox.getAttribute("aria-checked")).toBe("false");
    expect(toggle.getAttribute("aria-checked")).toBe("true");
  });

  it("RadioGroup has one tab stop and arrow keys move and choose", async () => {
    const change = vi.fn();
    render(
      <Field label="Digest frequency" group>
        <RadioGroup value="daily" options={options} onValueChange={change} />
      </Field>,
    );
    const group = screen.getByRole("radiogroup", { name: "Digest frequency" });
    const daily = within(group).getByRole("radio", { name: "Daily" });
    const weekly = within(group).getByRole("radio", { name: "Weekly" });
    expect(daily.tabIndex).toBe(0);
    expect(weekly.tabIndex).toBe(-1);
    expect(within(group).getByRole("radio", { name: "Never" }).getAttribute("aria-disabled")).toBe("true");
    daily.focus();
    await act(async () => {
      fireEvent.keyDown(daily, { key: "ArrowRight" });
    });
    expect(document.activeElement).toBe(weekly);
    expect(change).toHaveBeenCalledExactlyOnceWith("weekly", expect.anything());
    expect(daily.getAttribute("aria-checked")).toBe("true");
  });

  it.each([true, false])("RadioGroup associates every option with its form input (Field: %s)", (grouped) => {
    render(<NamedRadioForm grouped={grouped} />);
    const form = screen.getByRole<HTMLFormElement>("form", { name: "Preferences" });
    const group = within(form).getByRole("radiogroup", { name: "Digest frequency" });
    const inputs = [...group.querySelectorAll<HTMLInputElement>('input[type="radio"]')];
    expect(inputs.map(({ id }) => id)).not.toContain("");
    expect(new Set(inputs.map(({ id }) => id)).size).toBe(namedOptions.length);

    for (const { label, value } of namedOptions) {
      const option = within(group).getByRole("radio", { name: label });
      const input = inputs.find((item) => item.value === value);
      const caption = within(group).getByText<HTMLLabelElement>(label, { selector: "label" });
      expect(input).toBeDefined();
      expect(caption.control).toBe(input);
      act(() => caption.click());
      expect(option.getAttribute("aria-checked")).toBe("true");
      expect(
        within(group)
          .getAllByRole("radio")
          .filter((item) => item.tabIndex === 0),
      ).toEqual([option]);
      expect(new FormData(form).getAll("frequency")).toEqual([value]);
    }
  });

  it("RadioGroup follows caller selection without remounting or stealing focus", async () => {
    const change = vi.fn();
    const example = (value: string) => (
      <form aria-label="Preferences">
        <button type="button">Outside</button>
        <Field label="Digest frequency" group>
          <RadioGroup value={value} options={namedOptions} name="frequency" onValueChange={change} />
        </Field>
      </form>
    );
    const { rerender } = render(example("alpha"));
    const form = screen.getByRole<HTMLFormElement>("form", { name: "Preferences" });
    const group = within(form).getByRole("radiogroup", { name: "Digest frequency" });
    const alpha = within(group).getByRole("radio", { name: "Alpha" });
    const beta = within(group).getByRole("radio", { name: "Beta" });
    const gamma = within(group).getByRole("radio", { name: "Gamma" });
    const outside = within(form).getByRole("button", { name: "Outside" });
    const tabStop = () => [...group.querySelectorAll('[role="radio"][tabindex="0"]')];
    expect(tabStop()).toEqual([alpha]);
    outside.focus();
    rerender(example("beta"));
    expect(tabStop()).toEqual([beta]);
    expect(document.activeElement).toBe(outside);
    act(() => beta.focus());
    await act(async () => fireEvent.keyDown(beta, { key: "ArrowRight" }));
    expect(change).toHaveBeenCalledExactlyOnceWith("gamma", expect.anything());
    expect(document.activeElement).toBe(gamma);
    rerender(example("gamma"));
    expect(tabStop()).toEqual([gamma]);
    rerender(example("alpha"));
    expect(document.activeElement).toBe(gamma);
    expect(tabStop()).toEqual([alpha]);
    expect(new FormData(form).getAll("frequency")).toEqual(["alpha"]);
    change.mockClear();
    await act(async () => fireEvent.keyDown(gamma, { key: "ArrowLeft" }));
    expect(document.activeElement).toBe(beta);
    expect(change).toHaveBeenCalledExactlyOnceWith("beta", expect.anything());
  });

  it("Select Escape returns to its connected trigger after an app opens it", async () => {
    const changes = vi.fn();
    const example = (open: boolean) => (
      <ControlsProvider>
        <button type="button">Outside</button>
        <Select aria-label="Frequency" value="daily" options={options} open={open} onOpenChange={changes} />
      </ControlsProvider>
    );
    const { rerender } = render(example(false));
    const outside = screen.getByRole("button", { name: "Outside" });
    outside.focus();
    rerender(example(true));
    const option = screen.getByRole("option", { name: "Daily" });
    await act(async () => {
      option.focus();
      fireEvent.keyDown(option, { key: "Escape" });
    });
    expect(changes).toHaveBeenCalledWith(false, expect.objectContaining({ reason: "escape-key" }));
    await act(async () => rerender(example(false)));
    expect(document.activeElement).toBe(screen.getByRole("combobox", { name: "Frequency" }));
  });

  it("Select ArrowDown and Enter return focus to the trigger after an app opens it", async () => {
    const choose = vi.fn();
    const changeOpen = vi.fn();
    const example = (open: boolean, value = "daily") => (
      <ControlsProvider>
        <button type="button">Outside</button>
        <Select
          aria-label="Frequency"
          value={value}
          options={options}
          open={open}
          onOpenChange={changeOpen}
          onValueChange={choose}
        />
      </ControlsProvider>
    );
    const { rerender } = render(example(false));
    const trigger = screen.getByRole("combobox", { name: "Frequency" });
    screen.getByRole("button", { name: "Outside" }).focus();
    rerender(example(true));
    const daily = screen.getByRole("option", { name: "Daily" });
    await act(async () => daily.focus());
    await act(async () => fireEvent.keyDown(daily, { key: "ArrowDown" }));
    const weekly = screen.getByRole("option", { name: "Weekly" });
    expect(document.activeElement).toBe(weekly);
    await act(async () => fireEvent.keyDown(weekly, { key: "Enter" }));
    expect(choose).toHaveBeenCalledExactlyOnceWith("weekly", expect.anything());
    expect(changeOpen).toHaveBeenCalledExactlyOnceWith(false, expect.objectContaining({ reason: "item-press" }));
    await act(async () => rerender(example(false, "weekly")));
    expect(trigger.textContent).toContain("Weekly");
    expect(document.activeElement).toBe(trigger);
  });

  it("Select gives the trigger and listbox the caller's external name", () => {
    render(
      <ControlsProvider>
        <span id="frequency-label">Delivery frequency</span>
        <Select aria-labelledby="frequency-label" value="daily" options={options} open />
      </ControlsProvider>,
    );
    expect(screen.getByRole("combobox", { name: "Delivery frequency" })).toBeTruthy();
    expect(screen.getByRole("listbox", { name: "Delivery frequency" })).toBeTruthy();
  });

  it("Select rejects empty string options and values, reserving null for no selection", () => {
    const open = (value: string | null, choices = options) =>
      render(<Select aria-label="Frequency" value={value} options={choices} />);
    expect(() => open(null, [{ value: "", label: "Empty option" }])).toThrow("option values must be nonempty");
    expect(() => open("")).toThrow("option values must be nonempty");
    const { rerender } = render(
      <form aria-label="Preferences">
        <Select aria-label="Frequency" name="frequency" required value={null} placeholder="Choose" options={options} />
      </form>,
    );
    const form = screen.getByRole<HTMLFormElement>("form", { name: "Preferences" });
    expect(form.checkValidity()).toBe(false);
    expect(screen.getByText("Choose")).toBeTruthy();
    rerender(
      <form aria-label="Preferences">
        <Select aria-label="Frequency" name="frequency" required value="daily" placeholder="Choose" options={options} />
      </form>,
    );
    expect(form.checkValidity()).toBe(true);
    expect(new FormData(form).get("frequency")).toBe("daily");
  });

  it("axe checks the named controls and the real Select portal", async () => {
    render(
      <ControlsProvider>
        <Field label="Title">
          <Input />
        </Field>
        <Field label="Notes">
          <TextArea />
        </Field>
        <Field label="Notifications">
          <Checkbox />
        </Field>
        <Field label="Sync">
          <Switch />
        </Field>
        <Field label="Frequency" group>
          <RadioGroup value="daily" options={options} />
        </Field>
        <Field label="Digest">
          <Select value={null} placeholder="Choose frequency" options={options} open />
        </Field>
      </ControlsProvider>,
    );
    const select = screen.getByRole("combobox", { name: "Digest" });
    expect(select.textContent).toContain("Choose frequency");
    expect(select.getAttribute("aria-expanded")).toBe("true");
    const list = screen.getByRole("listbox", { name: "Digest" });
    expect(list.closest("[data-frostui-portals]")).not.toBeNull();
    expect(within(list).getByRole("option", { name: "Never" }).getAttribute("aria-disabled")).toBe("true");
    const results = await scanAccessibility();
    expect(results.violations).toEqual([]);
    expect(results.incomplete).toEqual([]);
    const checkedRules = new Map(results.passes.map(({ id, nodes }) => [id, nodes.length]));
    expect(checkedRules.get("label")).toBe(2);
    expect(checkedRules.get("aria-toggle-field-name")).toBe(8);
    expect(checkedRules.get("aria-allowed-attr")).toBeGreaterThan(7);
  });
});
