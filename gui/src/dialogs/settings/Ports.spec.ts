// @vitest-environment happy-dom
import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";
import { enableAutoUnmount, flushPromises } from "@vue/test-utils";
import { mountWithApp } from "@/test/mount";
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
  closeAllNotices();
  api.getPorts.mockResolvedValue(structuredClone(loaded));
  api.putPorts.mockResolvedValue({});
});
afterEach(() => {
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

<<<<<<< HEAD
  test("does not duplicate the custom inbound entry in port actions", async () => {
=======
  test("saves built-in access and authentication without reading the saved password", async () => {
    api.getPorts.mockResolvedValue({
      ...structuredClone(loaded),
      allowLocalHostAccess: false,
      localAuthentication: {
        enabled: true,
        username: "saved-user",
        passwordConfigured: true,
      },
    });
    const w = mountWithApp(PortsDialog);
    await flushPromises();

    expect(
      w.get<HTMLInputElement>('input[name="localAuthUsername"]').element.value,
    ).toBe("saved-user");
    expect(
      w.get<HTMLInputElement>('input[name="localAuthPassword"]').element.value,
    ).toBe("");
    expect(w.text()).not.toContain("server-side-secret");

    await w
      .get<HTMLInputElement>('input[name="localAuthUsername"]')
      .setValue("updated-user");
    w.findAllComponents({ name: "VSwitch" })[0].vm.$emit(
      "update:modelValue",
      true,
    );
    await w.get("form").trigger("submit");
    await flushPromises();

    expect(api.putPorts).toHaveBeenCalledWith({
      socks5: 20170,
      http: 20171,
      socks5WithPac: 1080,
      httpWithPac: 20172,
      api: { port: 23456, services: ["LoggerService", "StatsService"] },
      allowLocalHostAccess: true,
      localAuthentication: {
        enabled: true,
        username: "updated-user",
        password: "",
        clearPassword: false,
      },
    });
  });

  test("clears saved credentials only when authentication is disabled", async () => {
    api.getPorts.mockResolvedValue({
      ...structuredClone(loaded),
      allowLocalHostAccess: true,
      localAuthentication: {
        enabled: false,
        username: "saved-user",
        passwordConfigured: true,
      },
    });
    const w = mountWithApp(PortsDialog);
    await flushPromises();
    w.getComponent({ name: "VCheckbox" }).vm.$emit("update:modelValue", true);
    await w.get("form").trigger("submit");
    await flushPromises();

    expect(api.putPorts).toHaveBeenCalledWith(
      expect.objectContaining({
        localAuthentication: {
          enabled: false,
          username: "saved-user",
          password: "",
          clearPassword: true,
        },
      }),
    );
  });

  test("opens the custom inbound dialog from ports", async () => {
>>>>>>> 3d8ec032 (feat: configure local inbound authentication and host access)
    const w = mountWithApp(PortsDialog);
    await flushPromises();
    expect(w.findAll("button").map((button) => button.text())).not.toContain(
      en.customInbound.title,
    );
  });
});
