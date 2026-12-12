// @vitest-environment happy-dom
import { afterEach, describe, expect, test, vi } from "vitest";
import { createMessageSocket } from "./useWebSocket";

class FakeWebSocket {
  static instances: FakeWebSocket[] = [];

  onopen: ((this: WebSocket, ev: Event) => unknown) | null = null;
  onmessage: ((this: WebSocket, ev: MessageEvent) => unknown) | null = null;
  onclose: ((this: WebSocket, ev: CloseEvent) => unknown) | null = null;
  onerror: ((this: WebSocket, ev: Event) => unknown) | null = null;

  constructor(readonly url: string) {
    FakeWebSocket.instances.push(this);
  }

  close() {
    this.onclose?.call(this as unknown as WebSocket, new CloseEvent("close"));
  }
}

afterEach(() => {
  FakeWebSocket.instances = [];
  vi.unstubAllGlobals();
  localStorage.clear();
});

describe("the message socket", () => {
  test("uses a short-lived ticket instead of the saved JWT in its URL", async () => {
    vi.stubGlobal("WebSocket", FakeWebSocket);
    localStorage.setItem("backendAddress", "http://backend.test:2017");
    localStorage.setItem("token", "long-lived-session-token");
    const requestTicket = vi.fn().mockResolvedValue("short-lived-ticket");
    const socket = createMessageSocket({
      requestTicket,
      onMessage: vi.fn(),
      onOpen: vi.fn(),
    });

    socket.start();
    await new Promise((resolve) => setTimeout(resolve, 0));

    expect(requestTicket).toHaveBeenCalledOnce();
    expect(FakeWebSocket.instances).toHaveLength(1);
    expect(FakeWebSocket.instances[0].url).toBe(
      "ws://backend.test:2017/api/message?ticket=short-lived-ticket",
    );
    expect(FakeWebSocket.instances[0].url).not.toContain(
      "long-lived-session-token",
    );
    socket.stop();
  });
});
