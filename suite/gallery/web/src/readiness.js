// Animation frames can run before the web view receives its native viewport. Wait for
// another frame while both dimensions are zero; suite-live owns the deadline.
export async function waitForLayout(readLayout, nextFrame) {
  for (;;) {
    const { width, height, scale, box, font } = readLayout();
    if (width === 0 && height === 0) {
      await nextFrame();
      continue;
    }
    if (!font || width !== 800 || height !== 380 || scale !== 1 || box.height !== 28) {
      return `invalid layout ${width}x${height} scale=${scale} button=${box.height} font=${font}`;
    }
    return `layout ${Math.round(box.x + box.width / 2)} ${Math.round(box.y + box.height / 2)}`;
  }
}
