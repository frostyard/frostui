import { Avatar, Badge, CodeBlock, Empty, Loading, Problem, Progress, Spinner } from "@frostyard/frostui/controls";
import avatar from "./avatar.png";

export function SmallPartsExample() {
  return (
    <section aria-labelledby="small-parts-title" id="small-parts">
      <h2 id="small-parts-title">States and small parts</h2>
      <div className="small-parts-states">
        <Empty title="No results" description="Try a different search." />
        <div>
          <Loading label="Fetching files" />
          <Loading label="Loading preview" skeleton />
        </div>
        <Problem title="Could not open file" description="The original is unavailable." />
      </div>
      <div className="small-parts-samples">
        <Progress label="Files copied" value={62} />
        <Progress label="Checking for updates" value={null} />
        <div className="small-parts-inline">
          <Spinner label="Checking sync status" />
          <Badge>Draft</Badge>
          <Avatar name="Morgan Lane" src={avatar} />
          <Avatar name="Áine Quinn" />
        </div>
      </div>
      <CodeBlock text={"$ frost status\nReady to sync"} />
    </section>
  );
}

export function checkSmallPartsKeys({ showSmallParts, frames, monitor }) {
  const scene = () => document.getElementById("small-parts");
  const copyButton = () => scene()?.querySelector("[data-slot=code-block] button");
  const code = () => scene()?.querySelector("pre");
  const focused = (element) => element === document.activeElement && element?.matches(":focus-visible");

  document.addEventListener("keydown", async (event) => {
    if (!event.isTrusted) return;
    if (event.key === "v") {
      event.preventDefault();
      showSmallParts();
      const button = copyButton();
      button.focus();
      const portrait = () => scene().querySelector("[data-slot=avatar-image]");
      while (!portrait()?.naturalWidth && !monitor.violations.length) await frames();
      if (monitor.violations.length) return;
      const box = portrait().getBoundingClientRect();
      const indicators = [...scene().querySelectorAll("[data-slot=progress-indicator]")];
      const hasFill = indicators.length === 2 && indicators.every((indicator) => indicator.getBoundingClientRect().width > 0);
      const fallback = scene().querySelector("[aria-label='Áine Quinn'] [data-slot=avatar-fallback]");
      if (!focused(button) || fallback?.textContent !== "ÁQ" || !hasFill) {
        monitor.report("invalid small parts");
        return;
      }
      // Sample the solid center of the head in the local portrait fixture.
      monitor.report(`small-parts-ready ${Math.floor(box.left + box.width / 2)} ${Math.floor(box.top + box.height * 3 / 8)} 88D1DF`);
    } else if (scene() && event.key === "Enter" && document.activeElement === copyButton()) {
      const status = scene().querySelector("[data-slot=code-block] [role=status]");
      const observer = new MutationObserver(async () => {
        if (!status.textContent) return;
        observer.disconnect();
        await frames();
        const badge = status.querySelector("[data-slot=badge]");
        if (status.textContent !== "Copied" || !badge || !focused(copyButton())) {
          monitor.report("invalid Copy feedback or focus");
          return;
        }
        const box = badge.getBoundingClientRect();
        const color = getComputedStyle(badge).backgroundColor.match(/\d+/g).slice(0, 3)
          .map((value) => Number(value).toString(16).padStart(2, "0")).join("").toUpperCase();
        monitor.report(`code-copied ${Math.floor(box.left + 6)} ${Math.floor(box.top + box.height / 2)} ${color}`);
      });
      observer.observe(status, { childList: true, characterData: true, subtree: true });
    } else if (scene() && event.code === "Tab") {
      await frames();
      const next = event.shiftKey ? copyButton() : code();
      monitor.report(focused(next) ? (event.shiftKey ? "copy-focused" : "code-focused") : "invalid code keyboard path");
    }
  });
}
