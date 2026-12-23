type Props = { count: number };
export function Notice({count}: Props) {
  const retryLimit = 3;
  return <strong title="Attempts">{count} of {retryLimit}</strong>;
}
