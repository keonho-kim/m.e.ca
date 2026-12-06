// Purpose: Decode bounded host SSE envelopes without losing UTF-8 or binary native values.
// Pattern: Streaming protocol parser with explicit reader ownership.
// Usage: HostClient dispatches only completely reassembled envelopes.
// Related: examples/host/client.ts, api/meca/v1/host.proto.
export type HostCall = {
  connectionId: string;
  callId: string;
  kind: string;
  cursor: string;
  deadline?: string;
  workspaceId?: string;
  sessionId?: string;
  taskId?: string;
  agent?: string;
  payload?: string;
  part?: number;
  parts?: number;
};
export function encodeBytes(value: Uint8Array): string {
  let binary = "";
  for (let i = 0; i < value.length; i += 16384)
    binary += String.fromCharCode(...value.subarray(i, i + 16384));
  return btoa(binary);
}
export function decodeBytes(value: string): Uint8Array {
  return Uint8Array.from(atob(value), (character) => character.charCodeAt(0));
}

export async function* readHostEvents(
  body: ReadableStream<Uint8Array>,
  connection: { id: string; maxPayloadBytes?: string },
): AsyncGenerator<{ call: HostCall; payload: Uint8Array }> {
  const reader = body.getReader();
  const decoder = new TextDecoder("utf-8", { fatal: true });
  let buffer = "",
    pieces: Uint8Array[] = [],
    total = 0,
    cursor = "",
    part = 0;
  try {
    while (true) {
      const next = await reader.read();
      buffer += next.done ? decoder.decode() : decoder.decode(next.value, { stream: true });
      if (buffer.length > 2 * 1024 * 1024) throw new Error("Host frame exceeds its byte limit");
      let boundary: number;
      while ((boundary = buffer.indexOf("\n\n")) >= 0) {
        const frame = buffer.slice(0, boundary);
        buffer = buffer.slice(boundary + 2);
        const data = frame.split("\n").find((line) => line.startsWith("data: "));
        if (!data) continue;
        const call = JSON.parse(data.slice(6)) as HostCall;
        if (call.connectionId !== connection.id || typeof call.cursor !== "string" || !call.kind)
          throw new Error("Invalid host event identity");
        if ((call.part ?? 0) === 0) {
          pieces = [];
          total = 0;
          cursor = call.cursor;
          part = 0;
        }
        if ((call.part ?? 0) !== part++ || cursor !== call.cursor)
          throw new Error("Host chunk gap");
        const bytes = decodeBytes(call.payload ?? "");
        total += bytes.length;
        pieces.push(bytes);
        if (total > Number(connection.maxPayloadBytes ?? 67108864))
          throw new Error("Host payload limit");
        if (part < (call.parts ?? 1)) continue;
        const payload = new Uint8Array(total);
        let offset = 0;
        for (const piece of pieces) {
          payload.set(piece, offset);
          offset += piece.length;
        }
        yield { call, payload };
        pieces = [];
        total = 0;
      }
      if (next.done) return;
    }
  } finally {
    await reader.cancel().catch(() => {});
    reader.releaseLock();
  }
}
