import type { ButtonHTMLAttributes, HTMLAttributes } from "react";
import { Link, type LinkProps } from "react-router-dom";
import "./ui.css";

type ButtonVariant = "primary" | "secondary" | "dark";
type ButtonStyle = { variant?: ButtonVariant };

export function Button({
  variant = "primary",
  className = "",
  type = "button",
  ...props
}: ButtonHTMLAttributes<HTMLButtonElement> & ButtonStyle) {
  return (
    <button
      type={type}
      className={`ui-button ui-button--${variant} ${className}`}
      {...props}
    />
  );
}

export function ButtonLink({
  variant = "primary",
  className = "",
  ...props
}: LinkProps & ButtonStyle) {
  return (
    <Link
      className={`ui-button ui-button--${variant} ${className}`}
      {...props}
    />
  );
}

export function Chip({
  className = "",
  ...props
}: HTMLAttributes<HTMLSpanElement>) {
  return <span className={`ui-chip ${className}`} {...props} />;
}

export function BentoCard({
  tone = "surface",
  className = "",
  ...props
}: HTMLAttributes<HTMLElement> & {
  tone?: "surface" | "brand" | "muted" | "inverse";
}) {
  return (
    <section className={`ui-bento ui-bento--${tone} ${className}`} {...props} />
  );
}

export function NavItem({
  active = false,
  className = "",
  ...props
}: LinkProps & { active?: boolean }) {
  return (
    <Link
      className={`ui-nav-item ${className}`}
      aria-current={active ? "page" : undefined}
      {...props}
    />
  );
}
