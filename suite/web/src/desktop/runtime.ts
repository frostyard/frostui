type Runtime = { Call: { ByName: (name: string, ...args: unknown[]) => Promise<unknown> } };

// Use the runtime served by Wails; browser-only apps need not bundle it.
export function loadWailsRuntime(): Promise<Runtime> {
  const url = "/wails/runtime.js";
  return import(/* @vite-ignore */ url);
}
