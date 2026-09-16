import { contextBridge, ipcRenderer } from "electron";
import type { RpcMethodName, RpcMethods } from "../shared/rpc";

// The only thing the renderer can do is ask the main process to make an RPC
// call and get the (JSON-serializable) result back — no direct socket, node,
// or filesystem access, and no arbitrary IPC channel names.
const api = {
  rpc: <M extends RpcMethodName>(
    method: M,
    params?: RpcMethods[M]["params"],
  ): Promise<RpcMethods[M]["result"]> => ipcRenderer.invoke("rpc:call", method, params),
};

contextBridge.exposeInMainWorld("api", api);

export type Api = typeof api;
