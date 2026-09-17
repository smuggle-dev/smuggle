import { useEffect, useState } from "react";
import type { AuthStatusResult } from "../../shared/rpc";
import { screenAfterStatus, type Screen } from "./routing";
import Register from "./screens/Register";
import Login from "./screens/Login";
import Unlock from "./screens/Unlock";
import DeviceLinkWaiting from "./screens/DeviceLinkWaiting";
import Home from "./screens/Home";
import WorkspaceDetail from "./screens/WorkspaceDetail";
import Settings from "./screens/Settings";
import Billing from "./screens/Billing";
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

      {screen.name === "register" && (
        <Register onBack={() => setScreen({ name: "login" })} onDone={() => setScreen({ name: "home" })} />
      )}

      {screen.name === "login" && (
        <Login onChooseRegister={() => setScreen({ name: "register" })} onLoggedIn={() => refreshStatus()} />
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

      {screen.name === "home" && (
        <Home
          onLoggedOut={() => setScreen({ name: "login" })}
          onOpenWorkspace={(dir) => setScreen({ name: "workspaceDetail", dir })}
          onOpenSettings={() => setScreen({ name: "settings" })}
          onOpenBilling={() => setScreen({ name: "billing" })}
        />
      )}

      {screen.name === "workspaceDetail" && (
        <WorkspaceDetail dir={screen.dir} onBack={() => setScreen({ name: "home" })} />
      )}

      {screen.name === "settings" && <Settings onBack={() => setScreen({ name: "home" })} />}

      {screen.name === "billing" && <Billing onBack={() => setScreen({ name: "home" })} />}
    </main>
  );
}
