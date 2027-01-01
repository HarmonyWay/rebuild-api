import type { ReactNode } from "react";

/** Shared wordmark; navigation remains the responsibility of its parent. */
export function BrandLogo({ children }: { children?: ReactNode }) {
  return (
    <span className="brand-logo">
      rebuild<span className="brand-dot">.</span>
      {children}
    </span>
  );
}
