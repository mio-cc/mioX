"use client";

import { useEffect, useState } from "react";

import { TextShimmer } from "@/vendor/dsh/primitives/TextShimmer";
import type { RunProgress } from "@/v2/data/run-progress";
import css from "./RunningStatus.module.css";

const CLOCK_MS = 1000;
const WHALE_PATH = "M8.844 13.742C8.967 12.328 8.45 10.4 8.45 9.65C8.45 8.94 8.88 8.43 9.6 8.43C11.285 8.43 12.106 8.281 12.685 8.104C13.71 7.791 14.585 6.768 15.055 5.945C15.137 5.803 14.99 5.641 14.829 5.671C13.829 5.86 12.828 5.376 11.827 4.978C10.659 4.514 9.491 4.707 8.935 4.876C8.805 4.915 8.658 4.819 8.636 4.686C8.468 3.643 7.405 2.615 5.498 2.238C4.54 2.048 3.748 1.574 3.347 1.202C3.252 1.113 3.088 1.125 3.03 1.242C2.628 2.059 2.168 3.82 5.248 6.115C5.82 6.494 6.31 6.785 6.574 7.637C6.72 8.104 6.157 9.168 6.061 9.368C5.157 11.27 5.089 12.19 4.926 13.742";

export interface RunningStatusProps {
  readonly running: boolean;
  readonly divider?: boolean;
  readonly progress: RunProgress;
}

export function RunningStatus({ running, divider = false, progress }: RunningStatusProps): React.ReactNode {
  const [elapsed, setElapsed] = useState(0);
  useEffect(() => {
    if (!running) return;
    const startedAt = Date.now();
    setElapsed(0);
    const timer = setInterval(() => setElapsed(Math.floor((Date.now() - startedAt) / CLOCK_MS)), CLOCK_MS);
    return () => clearInterval(timer);
  }, [running]);
  if (!running) return null;
  return (
    <div className={css.running} data-chat-running data-divider={divider ? "" : undefined} data-run-error={progress.error || undefined}>
      <span className={css.visuallyHidden} role="status" aria-live="polite" aria-atomic="true">{progress.label}</span>
      <span className={css.runningDivider} aria-hidden="true" />
      <div className={css.runningContent}>
        <span className={css.runningIcon} aria-hidden="true">
          <svg width="100%" height="100%" viewBox="0 0 16 16" fill="none"><path d={WHALE_PATH} stroke="currentColor" strokeWidth={1} /></svg>
        </span>
        <div className={css.runCopy}>
          <TextShimmer active={!progress.error} className={css.runningText}>{progress.label}{elapsed > 0 ? ` · ${elapsed}秒` : ""}</TextShimmer>
          <span className={css.runDetail} title={progress.detail}>{progress.detail}</span>
        </div>
      </div>
    </div>
  );
}
