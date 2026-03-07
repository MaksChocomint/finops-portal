import type { InputHTMLAttributes } from "react";

type Props = InputHTMLAttributes<HTMLInputElement>;

export function UiInput(props: Props) {
  return <input {...props} />;
}
