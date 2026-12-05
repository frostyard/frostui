import { Avatar as AvatarPrimitive } from "@base-ui/react/avatar";

export interface AvatarProps {
  name: string;
  /** Optional image URL. The app's content security policy applies. */
  src?: string;
}

function initials(name: string) {
  const words = name.trim().split(/\s+/);
  const first = Array.from(words[0] ?? "")[0] ?? "";
  const last = words.length > 1 ? Array.from(words.at(-1) ?? "")[0] : "";
  return (first + (last ?? "")).toUpperCase();
}

/** A named portrait whose fallback uses the first and last name initials. */
export function Avatar({ name, src }: AvatarProps) {
  return (
    <AvatarPrimitive.Root
      data-slot="avatar"
      role="img"
      aria-label={name}
      className="inline-flex size-ui-row-h shrink-0 items-center justify-center overflow-hidden rounded-full bg-ui-badge align-middle text-list-preview font-semibold text-ui-foreground select-none"
    >
      {src && <AvatarPrimitive.Image data-slot="avatar-image" src={src} alt="" className="size-full object-cover" />}
      <AvatarPrimitive.Fallback data-slot="avatar-fallback" aria-hidden="true">
        {initials(name)}
      </AvatarPrimitive.Fallback>
    </AvatarPrimitive.Root>
  );
}
