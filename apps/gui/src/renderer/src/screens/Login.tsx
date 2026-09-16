import { useState, type FormEvent } from "react";
import type { AuthStatusResult } from "../../../shared/rpc";
import { useAsyncAction } from "../useAsyncAction";
import ErrorBanner from "../components/ErrorBanner";

interface Props {
  onBack: () => void;
  onLoggedIn: () => void;
}

export default function Login({ onBack, onLoggedIn }: Props) {
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const { run, pending, error } = useAsyncAction<AuthStatusResult>();

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    const result = await run(() => window.api.rpc("auth.login", { email, password }));
    if (result) onLoggedIn();
  }

  return (
    <>
      <h2>Log in</h2>
      {error && <ErrorBanner message={error} />}
      <form onSubmit={onSubmit}>
        <label>
          Email
          <input type="email" value={email} onChange={(e) => setEmail(e.target.value)} autoFocus required />
        </label>
        <label>
          Password
          <input type="password" value={password} onChange={(e) => setPassword(e.target.value)} required />
        </label>
        <div className="actions">
          <button className="btn btn-primary" type="submit" disabled={pending}>
            {pending ? "Logging in…" : "Log in"}
          </button>
          <button className="btn btn-link" type="button" onClick={onBack}>
            &larr; Back
          </button>
        </div>
      </form>
    </>
  );
}
