// Purpose: Demonstrate app-owned model preparation and normalized generation without paid calls.
// Pattern: Executable reference host.
// Usage: MECA_TOKEN=... bun run --cwd examples/host mock; start MECA with --external-host.
// Related: examples/host/client.ts, docs/host.md.
import { HostClient, type Handler } from "#host";

const token = process.env.MECA_TOKEN;
if (!token) throw new Error("Set MECA_TOKEN to the private server token");
const prepared = new Map<string, unknown>();
const prepare: Handler = async (call, input, _signal, emit) => {
  prepared.set(call.callId, input);
  await emit("done", { Ref: call.callId, Budget: { Window: 32768 }, InputSource: "unknown" });
};
const host = new HostClient({
  baseURL: process.env.MECA_URL ?? "http://127.0.0.1:8787",
  token,
  fetch,
  release: (ref) => {
    prepared.delete(ref);
  },
  handlers: {
    "model.prepare": prepare,
    "model.generate": async (_call, input, _signal, emit) => {
      if (!prepared.has((input as { Ref: string }).Ref)) throw new Error("Unknown preparation");
      await emit("done", { Done: true, Delta: "Connected through the external app." });
    },
  },
});
const connection = await host.register({
  protocol: "meca.host.v1",
  app: "example",
  version: "v1",
  models: [
    {
      ref: "chat",
      source: "synthetic",
      info: { id: "example-model", context_window: 32768 },
      tools: true,
      streaming: true,
    },
  ],
});
process.on("SIGINT", () => host.close());
console.log(`Registered ${connection.id}; select example/chat/v1 with model ID example-model`);
await host.run(connection);
