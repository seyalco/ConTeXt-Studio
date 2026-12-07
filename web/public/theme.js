// Blocking, same-origin bootstrap: choose a palette before the interface paints.
// Keep this preference rule in sync with useTheme; no inline-script CSP exception.
(() => {
  let preference;
  try {
    preference =
      localStorage.getItem("context-studio-theme") ||
      localStorage.getItem("context-lab-theme");
  } catch {}
  document.documentElement.dataset.theme =
    preference === "light" || preference === "dark"
      ? preference
      : matchMedia("(prefers-color-scheme: dark)").matches
        ? "dark"
        : "light";
})();
