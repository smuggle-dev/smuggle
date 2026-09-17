import { contextBridge, ipcRenderer } from "electron";
import type { RpcMethodName, RpcMethods } from "../shared/rpc";
import type { AccountSummary, PlanSlug } from "../shared/billing";

// The only things the renderer can do: ask the main process to make an RPC
// call and get the (JSON-serializable) result back, or open the native
// folder picker. No direct socket, node, or filesystem access, and no
// arbitrary IPC channel names.
const api = {
  rpc: <M extends RpcMethodName>(
    method: M,
    params?: RpcMethods[M]["params"],
  ): Promise<RpcMethods[M]["result"]> => ipcRenderer.invoke("rpc:call", method, params),

  // Resolves to the chosen absolute path, or null if the user cancelled.
  pickDirectory: (): Promise<string | null> => ipcRenderer.invoke("dialog:pickDirectory"),

  // Opens smuggle.dev/docs in the system browser.
  openDocs: (): Promise<void> => ipcRenderer.invoke("shell:openDocs"),

  // Billing: HTTPS straight to apps/web, not the daemon socket — see
  // src/main/index.ts's billingFetch.
  getAccountSummary: (): Promise<AccountSummary> => ipcRenderer.invoke("billing:getAccount"),
  startCheckout: (plan: PlanSlug): Promise<void> => ipcRenderer.invoke("billing:checkout", plan),
};

contextBridge.exposeInMainWorld("api", api);

export type Api = typeof api;
