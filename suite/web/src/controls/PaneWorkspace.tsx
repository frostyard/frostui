import type { ReactNode } from "react";
import { useNarrow } from "../react/useNarrow.js";
import { Button } from "./Button.js";
import { classes } from "./form-classes.js";
import { Resizable, type ResizablePane, type ResizableProps } from "./Resizable.js";
import { Sheet } from "./Sheet.js";
import { TitleBar } from "./TitleBar.js";

export interface PaneWorkspacePane extends ResizablePane {
  /** Names the inline pane, its narrow trigger, and its sheet. */
  label: string;
}

export interface PaneWorkspaceProps {
  toolbar: ReactNode;
  sidebar: PaneWorkspacePane;
  panes: readonly PaneWorkspacePane[];
  onSizesChange: ResizableProps["onSizesChange"];
  /** Localized label for the close button in each sheet. */
  closeLabel: string;
  className?: string;
}

/** A title-bar toolbar with resizable panes that open as sheets in narrow windows. */
export function PaneWorkspace({ toolbar, sidebar, panes, onSizesChange, closeLabel, className }: PaneWorkspaceProps) {
  const narrow = useNarrow();
  const allPanes = [sidebar, ...panes];

  return (
    <div className={classes("frostui-pane-workspace", className)} data-slot="pane-workspace">
      <TitleBar>
        {toolbar}
        {narrow && (
          <div className="frostui-pane-workspace-triggers">
            {allPanes.map(({ id, label, children }) => (
              <Sheet key={id} title={label} trigger={<Button variant="quiet">{label}</Button>} closeLabel={closeLabel}>
                {children}
              </Sheet>
            ))}
          </div>
        )}
      </TitleBar>
      {!narrow && (
        <Resizable
          className="frostui-pane-workspace-layout"
          panes={allPanes.map((pane) => ({
            ...pane,
            children:
              pane === sidebar ? (
                <aside className="frostui-pane-workspace-sidebar" aria-label={pane.label}>
                  {pane.children}
                </aside>
              ) : (
                <section className="frostui-pane-workspace-pane" aria-label={pane.label}>
                  {pane.children}
                </section>
              ),
          }))}
          onSizesChange={onSizesChange}
        />
      )}
    </div>
  );
}
