import React, { useEffect, useRef, useState } from 'react';

export default function CountUpNumber({
  value,
  decimals = 3,
  duration = 520,
  formatter,
}) {
  const target = Number(value);
  const [display, setDisplay] = useState(Number.isFinite(target) ? target : 0);
  const prevRef = useRef(0);

  useEffect(() => {
    if (!Number.isFinite(target)) {
      setDisplay(0);
      return;
    }

    const reduced =
      typeof window !== 'undefined' &&
      window.matchMedia('(prefers-reduced-motion: reduce)').matches;
    if (reduced) {
      prevRef.current = target;
      setDisplay(target);
      return;
    }

    const startVal = prevRef.current;
    const startTime = performance.now();
    let rafId;

    const tick = (now) => {
      const elapsed = now - startTime;
      const t = Math.min(1, elapsed / duration);
      // easeOutCubic
      const eased = 1 - Math.pow(1 - t, 3);
      const current = startVal + (target - startVal) * eased;
      setDisplay(current);
      if (t < 1) {
        rafId = requestAnimationFrame(tick);
      } else {
        prevRef.current = target;
        setDisplay(target);
      }
    };

    rafId = requestAnimationFrame(tick);
    return () => cancelAnimationFrame(rafId);
  }, [target, duration]);

  if (formatter) {
    return <span className="tabular-nums">{formatter(display)}</span>;
  }
  const rounded = (Math.round((display + Number.EPSILON) * Math.pow(10, decimals)) / Math.pow(10, decimals)).toFixed(decimals);
  return <span className="tabular-nums">{rounded}</span>;
}
