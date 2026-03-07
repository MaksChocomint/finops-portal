import type { ElementType, ReactNode } from "react";

type Props = {
  icon: ReactNode;
  children: ReactNode;
  className?: string;
  as?: ElementType;
};

export function UiSectionTitle({
  icon,
  children,
  className = "section-head",
  as: Component = "h2",
}: Props) {
  return (
    <Component className={className}>
      {icon}
      {children}
    </Component>
  );
}
