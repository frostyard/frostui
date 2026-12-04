// This classic script precedes the app, so the listener is active during mount.
(() => {
  const query = new URLSearchParams(location.search);
  const capture = query.has("capture");
  const probe = query.get("probe");
  const violations = [];
  let queue = Promise.resolve();

  function report(event) {
    if (!capture) {
      if (event.startsWith("violation")) console.error(event);
      return;
    }
    queue = queue.then(async () => {
      const response = await fetch("./gallery-event", { method: "POST", body: event });
      if (!response.ok) throw new Error(`gallery event rejected: ${response.status}`);
    });
    queue.catch(console.error);
  }

  document.addEventListener("securitypolicyviolation", (event) => {
    const detail = `violation ${event.effectiveDirective} ${event.blockedURI}`;
    violations.push(detail);
    report(detail);
  });
  window.addEventListener("error", (event) => {
    report(`invalid browser error: ${event.message || event.target?.src || event.target?.href || "resource load"}`);
  }, true);
  window.addEventListener("unhandledrejection", (event) => {
    report(`invalid unhandled rejection: ${event.reason}`);
  });
  report("armed");
  window.galleryMonitor = { report, violations };

  if (probe === "csp") {
    const script = document.createElement("script");
    script.textContent = "document.documentElement.dataset.sentinel = 'ran'";
    document.head.append(script);
  }
})();
