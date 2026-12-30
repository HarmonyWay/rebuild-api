import { BrandLogo } from "./BrandLogo";
import "./rebuild-loader.css";

export interface RebuildLoaderProps {
  variant?: "light" | "dark";
  size?: "sm" | "md" | "lg";
  fullscreen?: boolean;
  message?: string;
}

/** Render only while the owning operation is pending; no timers or task state. */
export function RebuildLoader({
  variant = "dark",
  size = "md",
  fullscreen = false,
  message,
}: RebuildLoaderProps) {
  return (
    <div
      className={`rebuild-loader rebuild-loader--${variant} rebuild-loader--${size}${fullscreen ? " rebuild-loader--fullscreen" : ""}`}
      role="status"
      aria-live="polite"
      aria-atomic="true"
    >
      <span className="rebuild-loader__wordmark" aria-hidden="true">
        <BrandLogo>
          <span className="rebuild-loader__dot">.</span>
          <span className="rebuild-loader__dot rebuild-loader__dot--last">
            .
          </span>
        </BrandLogo>
      </span>
      {message ? (
        <p className="rebuild-loader__message">{message}</p>
      ) : (
        <span className="rebuild-loader__accessible-text">Загрузка</span>
      )}
    </div>
  );
}
