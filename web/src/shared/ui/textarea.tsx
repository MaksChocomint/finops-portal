import type { TextareaHTMLAttributes } from "react";

type Props = TextareaHTMLAttributes<HTMLTextAreaElement>;

export function UiTextarea(props: Props) {
  return <textarea {...props} />;
}
