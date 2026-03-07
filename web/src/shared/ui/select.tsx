import type { SelectHTMLAttributes } from "react";

type Props = SelectHTMLAttributes<HTMLSelectElement>;

export function UiSelect(props: Props) {
  return <select {...props} />;
}
