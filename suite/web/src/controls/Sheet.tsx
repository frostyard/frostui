import { type DialogProps, DialogSurface } from "./Dialog.js";

const positions = {
  left: "inset-y-0 left-0 w-3/4 sm:w-1/2 data-starting-style:-translate-x-full data-ending-style:-translate-x-full",
  right: "inset-y-0 right-0 w-3/4 sm:w-1/2 data-starting-style:translate-x-full data-ending-style:translate-x-full",
  top: "inset-x-0 top-0 max-h-full data-starting-style:-translate-y-full data-ending-style:-translate-y-full",
  bottom: "inset-x-0 bottom-0 max-h-full data-starting-style:translate-y-full data-ending-style:translate-y-full",
};

export type SheetProps = DialogProps & { side?: keyof typeof positions };

export function Sheet({ side = "right", ...props }: SheetProps) {
  return (
    <DialogSurface
      {...props}
      placement={`fixed motion-safe:transition-transform motion-reduce:transition-none ${positions[side]}`}
    />
  );
}
