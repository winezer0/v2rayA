// @vitest-environment happy-dom
import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";
import { enableAutoUnmount, flushPromises } from "@vue/test-utils";
import { mountWithApp } from "@/test/mount";
import { closeAllDialogs, dialogState } from "@/composables/useDialog";
import { closeAllNotices, noticeState } from "@/composables/useNotify";
import en from "@/locales/en";

const api = vi.hoisted(() => ({
  getPorts: vi.fn(),
  putPorts: vi.fn(),
}));
vi.mock("@/api", () => api);

import PortsDialog from "./Ports.vue";

enableAutoUnmount(afterEach);
const loaded = {
  socks5: 20170,
  http: 20171,
  socks5WithPac: 1080,
  httpWithPac: 20172,
  api: { port: 23456, services: ["LoggerService", "StatsService"] },
};

beforeEach(() => {
  vi.resetAllMocks();
  localStorage.clear();
  closeAllDialogs();
  closeAllNotices();
  api.getPorts.mockResolvedValue(structuredClone(loaded));
  api.putPorts.mockResolvedValue({});
});
afterEach(() => {
  closeAllDialogs();
  closeAllNotices();
  localStorage.clear();
});

describe("the ports dialog", () => {
  test("loads and saves the port fields without exposing a service target", async () => {
    const w = mountWithApp(PortsDialog);
    await flushPromises();
    expect(api.getPorts).toHaveBeenCalledOnce();
    expect(w.find('input[name="backendAddress"]').exists()).toBe(false);
    const expected = {
      socks5: 20170,
      http: 20171,
      socks5WithPac: 1080,
      httpWithPac: 20172,
      api: 23456,
    };
    for (const [name, value] of Object.entries(expected)) {
      expect(
        w.get<HTMLInputElement>(`input[name="${name}"]`).element.value,
      ).toBe(String(value));
      await w.get(`input[name="${name}"]`).setValue(String(value + 1));
    }
    expect(w.findAll(".v-chip").map((chip) => chip.text())).toEqual([
      "LoggerService",
      "StatsService",
    ]);
    w.getComponent({ name: "VSelect" }).vm.$emit("update:modelValue", [
      "HandlerService",
    ]);
    await w.get("form").trigger("submit");
    await flushPromises();
    expect(api.putPorts).toHaveBeenCalledWith({
      socks5: 20171,
      http: 20172,
      socks5WithPac: 1081,
      httpWithPac: 20173,
      api: { port: 23457, services: ["HandlerService"] },
    });
    expect(w.emitted("close")).toEqual([[true]]);
    expect(w.find("code").exists()).toBe(false);
    expect(
      w
        .findAll(".v-alert")
        .map((alert) => alert.text())
        .join(" "),
    ).toContain("V2RAYA_ADDRESS");
  });

  test("keeps port fields unavailable when the current backend cannot load them", async () => {
    api.getPorts.mockRejectedValue(new Error("unreachable"));
    const w = mountWithApp(PortsDialog);
    await flushPromises();
    expect(w.find('input[name="socks5"]').exists()).toBe(false);
    expect(w.get(".v-alert").text()).toContain("unreachable");
    await w.get("form").trigger("submit");
    expect(api.putPorts).not.toHaveBeenCalled();
    expect(noticeState.current?.text).toContain("unreachable");
  });

  test("opens the custom inbound dialog from ports", async () => {
    const w = mountWithApp(PortsDialog);
    await flushPromises();
    expect(w.find('input[name="vmess"]').exists()).toBe(false);
    await w
      .findAll("button")
      .find((b) => b.text() === en.customInbound.title)!
      .trigger("click");
    expect(dialogState.stack.at(-1)?.component.name).toBe(
      "CustomInboundDialog",
    );
  });
});
