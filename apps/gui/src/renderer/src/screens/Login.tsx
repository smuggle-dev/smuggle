import { useState, type FormEvent } from "react";
import type { AuthStatusResult } from "../../../shared/rpc";
import { useAsyncAction } from "../useAsyncAction";
import ErrorBanner from "../components/ErrorBanner";

interface Props {
  onLoggedIn: () => void;
  onChooseRegister: () => void;
}

// The default screen when logged out — most launches are a returning user,
// not a new signup, so login (not a "welcome, pick one" choice screen) is
// what greets them. Signing up is one link away, not the other way around.
export default function Login({ onLoggedIn, onChooseRegister }: Props) {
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
      <p className="muted">Continuous, end-to-end-encrypted folder sync.</p>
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
        </div>
      </form>
      <p style={{ fontSize: "0.88rem" }}>
        Don&rsquo;t have an account?{" "}
        <button className="btn-link" type="button" onClick={onChooseRegister} style={{ display: "inline" }}>
          Sign up
        </button>
      </p>
    </>
  );
}
