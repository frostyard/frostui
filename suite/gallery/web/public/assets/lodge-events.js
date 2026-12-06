// Wails dispatches native events in the top window. The same-origin Lodge
// gallery iframe subscribes here while its own asset policy stays in force.
window.galleryJobEvents = import("/wails/runtime.js").then(({ Events }) => Events);
