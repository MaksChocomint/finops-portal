import type { ButtonHTMLAttributes, ReactNode } from "react";
import { cls } from "@/shared/lib/cls";

type Props = ButtonHTMLAttributes<HTMLButtonElement> & {
  variant?: "primary" | "secondary";
  size?: "md" | "sm";
  icon?: ReactNode;
};

export function UiButton({
  className,
  variant = "primary",
  size = "md",
  icon,
  children,
  ...props
}: Props) {
  return (
    <button
      className={cls(
        variant === "secondary" && "secondary-btn",
        size === "sm" && "mini",
        className,
      )}
      {...props}
    >
      {icon}
      {children}
    </button>
  );
}
