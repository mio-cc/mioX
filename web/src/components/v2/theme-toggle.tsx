"use client";

/**
 * Dark-theme toggle for the /v2 surface.
 *
 * DSH themes key off `body[data-ds-dark-theme]`, so the attribute lives on the
 * document body; the state is mirrored here because the button also renders the
 * current mode. Only mounted on /v2 while the migration is in progress.
 */
import { useAppearance } from "@/v2/data/appearance";
import { Button } from "@/vendor/dsh/primitives/Button";

export function ThemeToggle(): React.ReactNode {
  const { dark, toggleDark } = useAppearance();

  return (
    <Button variant="outline" size="sm" aria-pressed={dark} onClick={toggleDark}>
      {dark ? "浅色主题" : "深色主题"}
    </Button>
  );
}
