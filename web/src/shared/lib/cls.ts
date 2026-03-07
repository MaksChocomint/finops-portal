export function cls(...items: Array<string | false | null | undefined>) {
  return items.filter(Boolean).join(" ");
}
