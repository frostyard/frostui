export const chromeLayouts = {
  "close-only": { left: [], right: ["close"] },
  right: { left: [], right: ["minimize", "maximize", "close"] },
  left: { left: ["close", "minimize", "maximize"], right: [] },
} as const;
