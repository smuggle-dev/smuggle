import { execFile } from "node:child_process";
import { connect, type Socket } from "node:net";
import { homedir } from "node:os";
import { join } from "node:path";
import { promisify } from "node:util";
import { app } from "electron";
import { RpcClient } from "./rpcClient";

const execFileAsync = promisify(execFile);

// socketPath mirrors apps/cli/internal/ipc/socket_unix.go's SocketPath().
// macOS only for now — V1 is macOS-first, and the Go side's Windows/Linux
// paths differ (named pipe address, not a filesystem path, on Windows).
function socketPath(): string {
  return join(homedir(), "Library", "Application Support", "smuggle", "agent.sock");
}

// smuggleBinPath resolves the bundled CLI/daemon binary. In production it's
// inside the .app bundle's Resources (see docs/ROADMAP.md's packaging plan);
// in development, override with SMUGGLE_BIN or rely on it being on $PATH
// (`make install-cli`).
function smuggleBinPath(): string {
  if (app.isPackaged) {
    return join(process.resourcesPath, "bin", "smuggle");
  }
  return process.env.SMUGGLE_BIN || "smuggle";
}

function tryConnect(path: string, timeoutMs: number): Promise<Socket> {
  return new Promise((resolve, reject) => {
    const socket = connect(path);
    const timer = setTimeout(() => {
      socket.destroy();
      reject(new Error("connection timed out"));
    }, timeoutMs);
    socket.once("connect", () => {
      clearTimeout(timer);
      resolve(socket);
    });
    socket.once("error", (err) => {
      clearTimeout(timer);
      reject(err);
    });
  });
}

interface ServiceStatus {
  installed: boolean;
  active: boolean;
  label?: string;
}

async function serviceStatus(): Promise<ServiceStatus> {
  const { stdout } = await execFileAsync(smuggleBinPath(), ["service", "status", "--json"]);
  return JSON.parse(stdout) as ServiceStatus;
}

async function installService(): Promise<void> {
  await execFileAsync(smuggleBinPath(), ["service", "install"]);
}

function sleep(ms: number): Promise<void> {
  return new Promise((resolve) => setTimeout(resolve, ms));
}

// ensureDaemonRunning connects to the daemon's control socket, starting the
// background service itself first if it isn't already running or isn't
// currently active. This is what lets a first-run user reach a working app
// without ever touching a terminal.
export async function ensureDaemonRunning(log: (msg: string) => void = () => {}): Promise<RpcClient> {
  try {
    const socket = await tryConnect(socketPath(), 500);
    return new RpcClient(socket);
  } catch {
    // Not running yet — fall through to the install/retry path below.
  }

  log("daemon not responding; checking the background service...");
  let status: ServiceStatus;
  try {
    status = await serviceStatus();
  } catch (err) {
    throw new Error(`couldn't check the background service: ${(err as Error).message}`);
  }

  if (!status.installed) {
    log("background service not installed; installing it now...");
    await installService();
  } else if (!status.active) {
    // Registered but not currently active (e.g. crashed) — re-running
    // install re-registers and starts it; service.Install() is idempotent.
    log("background service installed but not active; restarting it...");
    await installService();
  }

  // The service was just (re)started; give it a moment to bind the socket.
  // A genuine first-ever `launchctl load` has more startup latency than a
  // crash-restart reconnect does — verified live: a real fresh install took
  // longer than the previous 6.7s total window and hit this exact error.
  const backoffMs = [200, 500, 1000, 2000, 3000, 4000, 5000];
  let lastErr: Error | undefined;
  for (const delay of backoffMs) {
    await sleep(delay);
    try {
      const socket = await tryConnect(socketPath(), 1000);
      return new RpcClient(socket);
    } catch (err) {
      lastErr = err as Error;
    }
  }
  throw new Error(`daemon didn't come up after starting the background service: ${lastErr?.message}`);
}
