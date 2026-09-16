import { useState } from "react";

// Wraps the loading/error bookkeeping every form in this app needs around an
// async action, without capturing the action itself — call run(fn) with a
// fresh closure each time (e.g. from an onSubmit handler) so it always sees
// current form state, rather than memoizing fn once and going stale.
export function useAsyncAction<R>() {
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function run(fn: () => Promise<R>): Promise<R | undefined> {
    setPending(true);
    setError(null);
    try {
      return await fn();
    } catch (err) {
      setError((err as Error).message);
      return undefined;
    } finally {
      setPending(false);
    }
  }

  return { run, pending, error, setError };
}
