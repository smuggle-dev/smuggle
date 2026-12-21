import { useState, type FormEvent } from "react";
import { useAsyncAction } from "../useAsyncAction";
import ErrorBanner from "../components/ErrorBanner";

interface Props {
  onBack: () => void;
  onDone: () => void;
}

export default function Register({ onBack, onDone }: Props) {
  const [username, setUsername] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [confirmPassword, setConfirmPassword] = useState("");
  const [recoveryKey, setRecoveryKey] = useState<string | null>(null);
  const [confirmed, setConfirmed] = useState(false);
  const { run, pending, error } = useAsyncAction<void>();

  const passwordTooShort = password.length > 0 && password.length < 8;
  const passwordsMismatch = confirmPassword.length > 0 && password !== confirmPassword;

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    await run(async () => {
      const result = await window.api.rpc("auth.register", { email, username, password });
      setRecoveryKey(result.recoveryKey);
    });
  }

  if (recoveryKey) {
    return (
      <>
        <h2>Save your recovery key</h2>
        <p>
          This is the <strong>only</strong> way to unlock Smuggle on a new device or recover your account if you
          forget your password. It&rsquo;s never shown again — save it in a password manager now.
        </p>
        <div className="recovery-key">{recoveryKey}</div>
        <label className="checkbox-row">
          <input type="checkbox" checked={confirmed} onChange={(e) => setConfirmed(e.target.checked)} />
          I&rsquo;ve saved my recovery key somewhere safe
        </label>
        <div className="actions">
          <button className="btn btn-primary" disabled={!confirmed} onClick={onDone}>
            Continue
          </button>
        </div>
      </>
    );
  }

  return (
    <>
      <h2>Create your account</h2>
      {error && <ErrorBanner message={error} />}
      <form onSubmit={onSubmit}>
        <label>
          Username
          <input
            type="text"
            value={username}
            onChange={(e) => setUsername(e.target.value.toLowerCase())}
            autoFocus
            required
            minLength={3}
            maxLength={30}
            pattern="[a-z0-9][\-a-z0-9]*"
          />
        </label>
        <label>
          Email
          <input type="email" value={email} onChange={(e) => setEmail(e.target.value)} required />
        </label>
        <label>
          Password
          <input type="password" value={password} onChange={(e) => setPassword(e.target.value)} required />
          {passwordTooShort && <span className="field-error">At least 8 characters</span>}
        </label>
        <label>
          Confirm password
          <input
            type="password"
            value={confirmPassword}
            onChange={(e) => setConfirmPassword(e.target.value)}
            required
          />
          {passwordsMismatch && <span className="field-error">Passwords don&rsquo;t match</span>}
        </label>
        <div className="actions">
          <button
            className="btn btn-primary"
            type="submit"
            disabled={pending || passwordTooShort || passwordsMismatch || confirmPassword.length === 0}
          >
            {pending ? "Creating account…" : "Create account"}
          </button>
          <button className="btn btn-link" type="button" onClick={onBack}>
            &larr; Back
          </button>
        </div>
      </form>
    </>
  );
}
