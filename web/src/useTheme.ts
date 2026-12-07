import { useEffect, useRef, useState } from "react";
export type Theme = "light" | "dark";
const storageKey = "context-studio-theme";
const legacyStorageKey = "context-lab-theme";
function savedTheme(): Theme | null {
  try {
    const value =
      localStorage.getItem(storageKey) ||
      localStorage.getItem(legacyStorageKey);
    return value === "dark" || value === "light" ? value : null;
  } catch {
    return null;
  }
}
export function useTheme() {
  const preference = useRef(savedTheme());
  const [theme, setTheme] = useState<Theme>(
    () =>
      preference.current ||
      (matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light"),
  );
  function apply(value: Theme) {
    document.documentElement.dataset.theme = value;
    setTheme(value);
  }
  useEffect(() => {
    const system = matchMedia("(prefers-color-scheme: dark)");
    const change = () => {
      if (!preference.current) apply(system.matches ? "dark" : "light");
    };
    const storage = (event: StorageEvent) => {
      if (event.key === storageKey || event.key === null) {
        preference.current = savedTheme();
        apply(preference.current || (system.matches ? "dark" : "light"));
      }
    };
    document.documentElement.dataset.theme = theme;
    system.addEventListener("change", change);
    window.addEventListener("storage", storage);
    return () => {
      system.removeEventListener("change", change);
      window.removeEventListener("storage", storage);
    };
  }, []);
  function toggleTheme() {
    const next: Theme = theme === "dark" ? "light" : "dark";
    preference.current = next;
    try {
      localStorage.setItem(storageKey, next);
    } catch {
      /* Keep the choice for this session when storage is unavailable. */
    }
    apply(next);
  }
  return { theme, toggleTheme };
}
