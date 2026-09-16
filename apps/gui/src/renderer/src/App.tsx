import { useEffect, useState } from "react";
import type { AuthStatusResult } from "../../shared/rpc";
import { screenAfterStatus, type Screen } from "./routing";
import Welcome from "./screens/Welcome";
import Register from "./screens/Register";
import Login from "./screens/Login";
import Unlock from "./screens/Unlock";
import DeviceLinkWaiting from "./screens/DeviceLinkWaiting";
import Home from "./screens/Home";
import ErrorBanner from "./components/ErrorBanner";
import LogoLockup from "./components/LogoLockup";

export default function App() {
  const [screen, setScreen] = useState<Screen>({ name: "loading" });

  async function refreshStatus(): Promise<AuthStatusResult | undefined> {
    try {
      const status = await window.api.rpc("auth.status");
      setScreen(screenAfterStatus(status));
      return status;
    } catch (err) {
      setScreen({ name: "connectError", message: (err as Error).message });
      return undefined;
    }
  }

  useEffect(() => {
    refreshStatus();
  }, []);

  useEffect(() => {
    console.log("screen ->", screen.name);
  }, [screen]);

  return (
    <main className="shell">
      <LogoLockup />
      {screen.name === "loading" && <p className="muted">Connecting to the sync daemon&hellip;</p>}

      {screen.name === "connectError" && (
        <>
          <ErrorBanner message={screen.message} />
          <button className="btn btn-secondary" onClick={() => refreshStatus()}>
            Retry
          </button>
        </>
      )}

      {screen.name === "welcome" && (
        <Welcome
          onChooseRegister={() => setScreen({ name: "register" })}
          onChooseLogin={() => setScreen({ name: "login" })}
        />
      )}

      {screen.name === "register" && (
        <Register onBack={() => setScreen({ name: "welcome" })} onDone={() => setScreen({ name: "home" })} />
      )}

      {screen.name === "login" && (
        <Login
          onBack={() => setScreen({ name: "welcome" })}
          onLoggedIn={() => {
            refreshStatus();
          }}
        />
      )}

      {screen.name === "unlock" && (
        <Unlock
          onUnlocked={() => setScreen({ name: "home" })}
          onDeviceLinkStarted={(linkId, fingerprint) => setScreen({ name: "deviceLinkWaiting", linkId, fingerprint })}
        />
      )}

      {screen.name === "deviceLinkWaiting" && (
        <DeviceLinkWaiting
          fingerprint={screen.fingerprint}
          onUnlocked={() => setScreen({ name: "home" })}
          onCancel={() => setScreen({ name: "unlock" })}
        />
      )}

      {screen.name === "home" && <Home onLoggedOut={() => setScreen({ name: "welcome" })} />}
    </main>
  );
}
