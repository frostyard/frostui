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
  const groupElement = useRef<HTMLDivElement>(null);
  const prefix = useId();
  const [revision, reconcile] = useReducer((revision: number) => revision + 1, 0);
  const panelId = (id: string) => `${prefix}-${encodeURIComponent(id)}`;
  const layout = Object.fromEntries(panes.map(({ id, size }) => [panelId(id), size]));

  const request = JSON.stringify([orientation, revision, panes.map(({ id, size, minSize }) => [id, size, minSize])]);
  const appliedRequest = useRef<string>(undefined);
  const retryLayout = useRef<() => void>(undefined);

  useLayoutEffect(() => {
    if (appliedRequest.current === request) return;
    const ids = Object.keys(layout);
    if (ids.length === 0) return;

    let cancelled = false;
    let observer: ResizeObserver | undefined;
    const apply = () => {
      const group = groupRef.current;
      if (cancelled || !group || appliedRequest.current === request) return;
      const current = group.getLayout();
      if (Object.keys(current).length !== ids.length || !ids.every((id) => Object.hasOwn(current, id))) {
        // A hidden group can resume with the last reported layout, so its
        // deduplicated layout callback might not fire when it becomes visible.
        if (!observer && groupElement.current) {
          observer = new ResizeObserver(schedule);
          observer.observe(groupElement.current);
        }
        return;
      }

      group.setLayout(layout);
      appliedRequest.current = request;
      retryLayout.current = undefined;
      observer?.disconnect();
    };

    // Panel registration in 4.27.0 schedules a follow-up layout commit.
    // Wait for it to publish the current pane set and minimums.
    const schedule = () => queueMicrotask(apply);
    retryLayout.current = schedule;
    schedule();
    return () => {
      cancelled = true;
      retryLayout.current = undefined;
      observer?.disconnect();
    };
  });

  return (
    <Group
      className={classes("frostui-resizable", className)}
      data-slot="resizable-panel-group"
      defaultLayout={layout}
      disableCursor
      elementRef={groupElement}
      groupRef={groupRef}
      orientation={orientation}
      onLayoutChange={() => retryLayout.current?.()}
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
