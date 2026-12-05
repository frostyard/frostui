import { Fragment, type ReactNode, useId, useLayoutEffect, useReducer, useRef } from "react";
import { Group, Panel, Separator, useGroupRef } from "react-resizable-panels";
import { classes } from "./form-classes.js";

export interface ResizablePane {
  id: string;
  size: number;
  minSize?: number;
  children: ReactNode;
  /** Names the resize handle after this pane, when there is one. */
  resizeLabel: string;
}

export interface ResizableProps {
  panes: readonly ResizablePane[];
  orientation?: "horizontal" | "vertical";
  onSizesChange: (sizes: Record<string, number>) => void;
  className?: string;
}

export function Resizable({ panes, orientation = "horizontal", onSizesChange, className }: ResizableProps) {
  const groupRef = useGroupRef();
  const prefix = useId();
  const [revision, reconcile] = useReducer((revision: number) => revision + 1, 0);
  const panelId = (id: string) => `${prefix}-${encodeURIComponent(id)}`;
  const layout = Object.fromEntries(panes.map(({ id, size }) => [panelId(id), size]));

  const request = JSON.stringify([orientation, revision, panes.map(({ id, size, minSize }) => [id, size, minSize])]);
  const lastRequest = useRef<string>(undefined);

  useLayoutEffect(() => {
    const group = groupRef.current;
    if (!group || lastRequest.current === request) return;
    lastRequest.current = request;
    const current = group.getLayout();
    if (panes.length && panes.every(({ id }) => current[panelId(id)] !== undefined)) {
      group.setLayout(layout);
    }
  });

  return (
    <Group
      className={classes("frostui-resizable", className)}
      data-slot="resizable-panel-group"
      defaultLayout={layout}
      disableCursor
      groupRef={groupRef}
      orientation={orientation}
      onLayoutChanged={(next, { isUserInteraction }) => {
        if (!isUserInteraction) return;
        const entries: [string, number][] = [];
        for (const { id } of panes) {
          const size = next[panelId(id)];
          if (size === undefined) return;
          entries.push([id, size]);
        }
        onSizesChange(Object.fromEntries(entries));
        // Reapply the props even if the app declines and doesn't render.
        reconcile();
      }}
    >
      {panes.map(({ id, children, minSize = 0, resizeLabel }, index) => (
        <Fragment key={id}>
          <Panel data-slot="resizable-panel" id={panelId(id)} minSize={`${minSize}%`}>
            {children}
          </Panel>
          {index < panes.length - 1 && (
            <Separator
              aria-label={resizeLabel}
              disableDoubleClick
              className="frostui-resizable-handle"
              data-slot="resizable-handle"
            />
          )}
        </Fragment>
      ))}
    </Group>
  );
}
