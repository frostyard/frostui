(async () => {
  for (;;) {
    const response = await fetch("/_suite/admission", { cache: "no-store" });
    if (!response.ok) return;
    const state = await response.text();
    if (state === "pending") continue;
    if (state === "installed") {
      const address = new URL(location.href);
      address.hash = "";
      location.replace(address.href);
    }
    return;
  }
})().catch(() => {});
