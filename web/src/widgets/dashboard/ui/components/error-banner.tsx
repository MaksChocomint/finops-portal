type Props = {
  error: string;
};

export function ErrorBanner({ error }: Props) {
  if (!error) return null;
  return <div className="error panel">{error}</div>;
}
