import type { Socket } from "node:net";
import type { JsonRpcRequest, JsonRpcResponse, RpcMethodName, RpcMethods } from "../shared/rpc";
import { RpcError } from "../shared/rpc";

interface Pending {
  resolve: (value: unknown) => void;
  reject: (err: Error) => void;
}

// RpcClient speaks the daemon's newline-delimited JSON-RPC 2.0 protocol
// (apps/cli/internal/ipc/server.go) over an already-connected socket. One
// instance per connection; reconnecting means constructing a new one.
export class RpcClient {
  private socket: Socket;
  private buffer = "";
  private nextId = 1;
  private pending = new Map<number, Pending>();
  private closed = false;

  constructor(socket: Socket) {
    this.socket = socket;
    socket.on("data", (chunk: Buffer) => this.onData(chunk));
    socket.on("close", () => this.fail(new Error("daemon connection closed")));
    socket.on("error", (err) => this.fail(err));
  }

  call<M extends RpcMethodName>(
    method: M,
    params?: RpcMethods[M]["params"],
  ): Promise<RpcMethods[M]["result"]> {
    if (this.closed) {
      return Promise.reject(new Error("daemon connection is closed"));
    }
    const id = this.nextId++;
    const req: JsonRpcRequest = { jsonrpc: "2.0", id, method, params };
    return new Promise((resolve, reject) => {
      this.pending.set(id, { resolve: resolve as (v: unknown) => void, reject });
      this.socket.write(JSON.stringify(req) + "\n");
    });
  }

  close(): void {
    this.socket.destroy();
  }

  private onData(chunk: Buffer): void {
    this.buffer += chunk.toString("utf8");
    let idx: number;
    while ((idx = this.buffer.indexOf("\n")) >= 0) {
      const line = this.buffer.slice(0, idx);
      this.buffer = this.buffer.slice(idx + 1);
      if (line.trim() !== "") this.handleLine(line);
    }
  }

  private handleLine(line: string): void {
    let msg: JsonRpcResponse;
    try {
      msg = JSON.parse(line);
    } catch {
      return; // not a well-formed response — nothing sensible to do but drop it
    }
    const pending = this.pending.get(msg.id);
    if (!pending) return; // stale/unknown id — ignore rather than throw
    this.pending.delete(msg.id);
    if (msg.error) {
      pending.reject(new RpcError(msg.error.message, msg.error.code));
    } else {
      pending.resolve(msg.result);
    }
  }

  private fail(err: Error): void {
    this.closed = true;
    for (const p of this.pending.values()) p.reject(err);
    this.pending.clear();
  }
}
