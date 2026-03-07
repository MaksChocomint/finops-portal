import type { ElementType, HTMLAttributes } from "react";
import { cls } from "@/shared/lib/cls";

type Props = HTMLAttributes<HTMLElement> & {
  as?: ElementType;
};

export function UiPanel({ as: Component = "article", className, ...props }: Props) {
  return <Component className={cls("panel", className)} {...props} />;
}
