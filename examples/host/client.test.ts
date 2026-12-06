// Purpose: Verify split UTF-8 delivery and lost acknowledgements never replay app effects.
// Pattern: Deterministic injected-transport acceptance test.
// Usage: bun run --cwd examples/host test.
// Related: examples/host/client.ts.
import { expect, test } from "bun:test";
import { HostClient } from "#host";
import { encodeBytes } from "#host/wire";

test("reconnect and lost acknowledgement resend response bytes without rerunning the handler", async () => {
  const acked = Promise.withResolvers<void>(),
    replayed = Promise.withResolvers<void>();
  const bodies: string[] = [];
  let runs = 0,
    reads = 0;
  const event = {
    cursor: "1",
    connectionId: "host",
    callId: "call",
    kind: "tool.execute",
    agent: "팀",
    deadline: new Date(Date.now() + 10000).toISOString(),
    parts: 1,
    payload: encodeBytes(new TextEncoder().encode(JSON.stringify({ text: "한글" }))),
  };
  const bytes = new TextEncoder().encode(`event: call\ndata: ${JSON.stringify(event)}\n\n`);
  const host = new HostClient({
    baseURL: "http://localhost:8787",
    token: "synthetic-private-token",
    fetch: (async (url: URL | RequestInfo, init?: RequestInit) => {
      if (String(url).includes("/events?")) {
        reads++;
        if (reads > 1) {
          expect(new URL(String(url)).searchParams.get("after")).toBe("1");
          replayed.resolve();
        }
        return new Response(
          new ReadableStream({
            start(controller) {
              for (let i = 0; i < bytes.length; i += 3) controller.enqueue(bytes.slice(i, i + 3));
              controller.close();
            },
          }),
        );
      }
      bodies.push(String(init?.body));
      if (bodies.length === 1) throw new TypeError("lost response after server acceptance");
      expect(bodies[1]).toBe(bodies[0]);
      acked.resolve();
      return Response.json({ sequence: "1" });
    }) as typeof fetch,
    handlers: {
      "tool.execute": async (call, input, _signal, emit) => {
        runs++;
        expect(call.agent).toBe("팀");
        expect(input).toEqual({ text: "한글" });
        await emit("done", { saved: true });
      },
    },
  });
  const running = host.run({ id: "host" }).catch(() => {});
  await Promise.all([acked.promise, replayed.promise]);
  host.close();
  await running;
  expect(runs).toBe(1);
  expect(bodies).toHaveLength(2);
});
