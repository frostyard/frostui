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
