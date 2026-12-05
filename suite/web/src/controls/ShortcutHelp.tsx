import { chordKeycaps, type KeyBinding, type KeyPlatform } from "../keymap.js";
import { Dialog, type DialogProps } from "./Dialog.js";

export type ShortcutHelpProps = Omit<DialogProps, "children"> & {
  bindings: readonly KeyBinding[];
  platform: KeyPlatform;
};

/** Show the app's bindings in the order their groups first appear. */
export function ShortcutHelp({ bindings, platform, ...dialog }: ShortcutHelpProps) {
  const groups = new Map<string, KeyBinding[]>();
  for (const binding of bindings) {
    const group = groups.get(binding.group);
    if (group) group.push(binding);
    else groups.set(binding.group, [binding]);
  }

  return (
    <Dialog {...dialog}>
      {Array.from(groups, ([group, items]) => (
        <div key={group}>
          <h3 className="font-semibold">{group}</h3>
          <dl className="grid grid-cols-[minmax(0,1fr)_auto] items-baseline gap-x-ui-pad-x gap-y-[calc(var(--ui-pad-x)/2)]">
            {items.map(({ id, label, chord }) => (
              <div key={id} className="contents">
                <dt>{label}</dt>
                <dd className="flex flex-wrap justify-end gap-[calc(var(--ui-pad-x)/2)]">
                  {chordKeycaps(chord, platform).map((key) => (
                    <Kbd key={key}>{key}</Kbd>
                  ))}
                </dd>
              </div>
            ))}
          </dl>
        </div>
      ))}
    </Dialog>
  );
}

function Kbd({ children }: { children: string }) {
  return (
    <kbd
      data-slot="kbd"
      className="pointer-events-none inline-flex min-w-[calc(var(--ui-control-h)/2)] select-none items-center justify-center rounded-ui-control border border-ui-border bg-ui-code px-[calc(var(--ui-pad-x)/2)] font-mono text-ui-foreground"
    >
      {children}
    </kbd>
  );
}
