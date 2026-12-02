"use client";

import { useCallback } from "react";

import { persistPreference } from "@/lib/preferences/preferences-storage";
import type { ResolvedThemeMode, ThemeMode } from "@/lib/preferences/theme";
import { usePreferencesStore } from "@/stores/preferences/preferences-provider";

export function syncDarkThemeAttribute(resolved: ResolvedThemeMode): void {
  document.body.toggleAttribute("data-ds-dark-theme", resolved === "dark");
}
/** One presentation preference shared by the shell, settings and component probes. */
export function useAppearance(): {
  mode: ThemeMode;
  dark: boolean;
  setMode: (mode: ThemeMode) => void;
  toggleDark: () => void;
} {
  const mode = usePreferencesStore((state) => state.themeMode);
  const dark = usePreferencesStore((state) => state.resolvedThemeMode === "dark");
  const setThemeMode = usePreferencesStore((state) => state.setThemeMode);
  const setMode = useCallback(
    (next: ThemeMode) => {
      setThemeMode(next);
      void persistPreference("theme_mode", next);
    },
    [setThemeMode],
  );
  const toggleDark = useCallback(() => setMode(dark ? "light" : "dark"), [dark, setMode]);
  return { mode, dark, setMode, toggleDark };
}
