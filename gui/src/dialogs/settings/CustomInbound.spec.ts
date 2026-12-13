// @vitest-environment happy-dom
import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";
import { enableAutoUnmount, flushPromises } from "@vue/test-utils";
import type { VueWrapper } from "@vue/test-utils";
import { mountWithApp } from "@/test/mount";
import { closeAllDialogs } from "@/composables/useDialog";
import { closeAllNotices, noticeState } from "@/composables/useNotify";
import en from "@/locales/en";

const api = vi.hoisted(() => ({
  getOutbounds: vi.fn(),
  postCustomInbound: vi.fn(),
  putCustomInbound: vi.fn(),
}));
vi.mock("@/api", () => api);

import CustomInboundDialog from "./CustomInbound.vue";

enableAutoUnmount(afterEach);
beforeEach(() => {
  vi.resetAllMocks();
  closeAllDialogs();
  closeAllNotices();
  api.getOutbounds.mockResolvedValue({ outbounds: ["PROXY", "OTHER"] });
  api.postCustomInbound.mockResolvedValue(undefined);
  api.putCustomInbound.mockResolvedValue(undefined);
});
afterEach(() => {
  closeAllDialogs();
  closeAllNotices();
});

function select(w: VueWrapper, label: string, value: string) {
  w.findAllComponents({ name: "VSelect" })
    .find((c) => c.props("label") === label)!
    .vm.$emit("update:modelValue", value);
}

describe("the custom inbound dialog", () => {
  test("prefills an inbound and updates it without changing its VMess ID", async () => {
    const inbound = {
      tag: "vmess-home",
      protocol: "vmess" as const,
      port: 2027,
      clientId: "26a59650-f7e4-4466-a63d-64737de720b0",
      outbound: "OTHER",
      outboundType: "direct",
      routingARules: "",
      username: "",
      password: "",
    };
    const w = mountWithApp(CustomInboundDialog, { props: { inbound } });
    await flushPromises();

    expect(w.get<HTMLInputElement>('input[name="tag"]').element.value).toBe(
      "vmess-home",
    );
    expect(w.get<HTMLInputElement>('input[name="tag"]').element.disabled).toBe(
      true,
    );
    expect(
      w
        .findAllComponents({ name: "VSelect" })
        .find((select) => select.props("label") === en.customInbound.protocol)
        ?.props("disabled"),
    ).toBe(true);
    expect(w.get<HTMLInputElement>('input[name="port"]').element.value).toBe(
      "2027",
    );
    await w.get('input[name="port"]').setValue("2030");
    await w.get("form").trigger("submit");
    await flushPromises();

    expect(api.putCustomInbound).toHaveBeenCalledWith(
      expect.objectContaining({
        tag: "vmess-home",
        protocol: "vmess",
        port: 2030,
        clientId: inbound.clientId,
        outbound: "OTHER",
      }),
    );
    expect(api.postCustomInbound).not.toHaveBeenCalled();
    expect(w.emitted("close")).toEqual([[true]]);
  });

  test("shows local-host access guidance from a question-mark help button", async () => {
    const w = mountWithApp(CustomInboundDialog);
    await flushPromises();

    const help = w.get(
      `button[aria-label="${en.operations.helpManual}: ${en.customInbound.allowLocalHostAccess}"]`,
    );
    expect(w.text()).not.toContain(en.customInbound.allowLocalHostAccessHint);

    await help.trigger("click");
    await flushPromises();
    expect(document.body.textContent).toContain(
      en.customInbound.allowLocalHostAccessHint,
    );
  });

  test("loads outbounds, then adds the legacy RoutingA body", async () => {
    const w = mountWithApp(CustomInboundDialog);
    await flushPromises();
    expect(api.getOutbounds).toHaveBeenCalledOnce();
    const outbound = w
      .findAllComponents({ name: "VSelect" })
      .find((c) => c.props("label") === en.customInbound.outbound)!;
    expect(outbound.text()).toContain("PROXY");
    expect(outbound.props("items")).toEqual(["PROXY", "OTHER"]);
    await w.get('input[name="tag"]').setValue("  home  ");
    await w.get('input[name="port"]').setValue("10802");
    select(w, en.customInbound.protocol, "http");
    select(w, en.customInbound.outbound, "OTHER");
    select(w, en.customInbound.outboundType, "routingA");
    await flushPromises();
    await w.get('textarea[name="routingARules"]').setValue("default: proxy\n");
    await w.get('input[name="username"]').setValue(" alice ");
    await w.get('input[name="password"]').setValue(" secret ");
    const accessChecks = w.findAllComponents({ name: "VCheckbox" });
    accessChecks
      .find((check) => check.props("label") === en.customInbound.allowLAN)!
      .vm.$emit("update:modelValue", true);
    accessChecks
      .find(
        (check) =>
          check.props("label") === en.customInbound.allowLocalHostAccess,
      )!
      .vm.$emit("update:modelValue", true);
    const body = {
      tag: "home",
      protocol: "http",
      port: 10802,
      outbound: "OTHER",
      outboundType: "routingA",
      routingARules: "default: proxy\n",
      username: "alice",
      password: " secret ",
      allowLANConn: true,
      allowLocalHostAccess: true,
    };
    await w.get("form").trigger("submit");
    await flushPromises();
    expect(api.postCustomInbound).toHaveBeenCalledWith(body);
    expect(w.emitted("close")).toEqual([[true]]);
  });

  test("does not submit hidden RoutingA rules in direct mode", async () => {
    const w = mountWithApp(CustomInboundDialog);
    await flushPromises();
    await w.get('input[name="tag"]').setValue("direct");
    await w.get('input[name="port"]').setValue("65535");
    await w.get('input[name="username"]').setValue("direct-user");
    await w.get('input[name="password"]').setValue("direct-password");
    select(w, en.customInbound.outboundType, "routingA");
    await flushPromises();
    await w.get('textarea[name="routingARules"]').setValue("default: proxy");
    select(w, en.customInbound.outboundType, "direct");
    await flushPromises();
    await w.get("form").trigger("submit");
    await flushPromises();
    expect(api.postCustomInbound).toHaveBeenCalledWith({
      tag: "direct",
      protocol: "socks",
      port: 65535,
      outbound: "PROXY",
      outboundType: "direct",
      routingARules: "",
      username: "direct-user",
      password: "direct-password",
      allowLANConn: false,
      allowLocalHostAccess: false,
    });
    expect(w.emitted("close")).toEqual([[true]]);
  });

  test("generates both credentials for SOCKS and HTTP inbounds", async () => {
    const w = mountWithApp(CustomInboundDialog);
    await flushPromises();

    for (const protocol of ["socks", "http"]) {
      select(w, en.customInbound.protocol, protocol);
      await flushPromises();
      const generate = w
        .findAll("button")
        .find((button) => button.text() === en.customInbound.generatePassword)!;
      await generate.trigger("click");

      const username = w.get<HTMLInputElement>('input[name="username"]').element
        .value;
      const password = w.get<HTMLInputElement>('input[name="password"]').element
        .value;
      expect(
        w.get<HTMLInputElement>('input[name="username"]').element.required,
      ).toBe(true);
      expect(
        w.get<HTMLInputElement>('input[name="password"]').element.required,
      ).toBe(true);
      expect(username).toMatch(/^[A-Za-z0-9_-]{22}$/);
      expect(password).toMatch(/^[A-Za-z0-9_-]{32}$/);
      expect(username).not.toBe(password);
    }
  });

  test("adds a Shadowsocks inbound with independent UDP and access settings", async () => {
    const w = mountWithApp(CustomInboundDialog);
    await flushPromises();
    await w.get('input[name="tag"]').setValue("ss-lan");
    await w.get('input[name="port"]').setValue("10803");
    select(w, en.customInbound.protocol, "shadowsocks");
    await flushPromises();
    expect(
      w.get('input[name="password"]').element.closest(".v-col")?.classList,
    ).toContain("v-col--cols-sm-6");
    const generatePassword = w
      .findAll("button")
      .find((button) => button.text() === en.customInbound.generatePassword)!;
    expect(generatePassword.element.closest(".v-col")?.classList).toContain(
      "v-col--cols-sm-6",
    );
    await w.get('input[name="password"]').setValue("test-password");

    const checks = w.findAllComponents({ name: "VCheckbox" });
    const passwordColumn = w
      .get('input[name="password"]')
      .element.closest(".v-col");
    const udpColumn = checks
      .find((check) => check.props("label") === en.customInbound.udp)!
      .element.closest(".v-col")!;
    expect(passwordColumn?.compareDocumentPosition(udpColumn)).toBe(
      Node.DOCUMENT_POSITION_FOLLOWING,
    );
    checks
      .find((check) => check.props("label") === en.customInbound.udp)!
      .vm.$emit("update:modelValue", false);
    checks
      .find((check) => check.props("label") === en.customInbound.allowLAN)!
      .vm.$emit("update:modelValue", true);
    await flushPromises();
    await w.get("form").trigger("submit");
    await flushPromises();

    expect(api.postCustomInbound).toHaveBeenCalledWith({
      tag: "ss-lan",
      protocol: "shadowsocks",
      port: 10803,
      outbound: "PROXY",
      outboundType: "direct",
      routingARules: "",
      username: "",
      password: "test-password",
      method: "aes-256-gcm",
      udp: false,
      allowLANConn: true,
      allowLocalHostAccess: false,
    });
    expect(w.emitted("close")).toEqual([[true]]);
  });

  test("adds VMess with independent listener and local-host access settings", async () => {
    const w = mountWithApp(CustomInboundDialog);
    await flushPromises();
    await w.get('input[name="tag"]').setValue("vmess-lan");
    await w.get('input[name="port"]').setValue("10804");
    select(w, en.customInbound.protocol, "vmess");
    await flushPromises();

    expect(w.text()).toContain(en.customInbound.vmessClientHint);
    expect(w.find('input[name="username"]').exists()).toBe(false);
    expect(w.find('input[name="password"]').exists()).toBe(false);
    const checks = w.findAllComponents({ name: "VCheckbox" });
    checks
      .find((check) => check.props("label") === en.customInbound.allowLAN)!
      .vm.$emit("update:modelValue", true);
    checks
      .find(
        (check) =>
          check.props("label") === en.customInbound.allowLocalHostAccess,
      )!
      .vm.$emit("update:modelValue", true);
    await w.get("form").trigger("submit");
    await flushPromises();

    expect(api.postCustomInbound).toHaveBeenCalledWith({
      tag: "vmess-lan",
      protocol: "vmess",
      port: 10804,
      outbound: "PROXY",
      outboundType: "direct",
      routingARules: "",
      username: "",
      password: "",
      allowLANConn: true,
      allowLocalHostAccess: true,
    });
    expect(w.emitted("close")).toEqual([[true]]);
  });

  test("validates required fields and retains input after a failed save", async () => {
    api.getOutbounds.mockResolvedValue({ outbounds: [] });
    const w = mountWithApp(CustomInboundDialog);
    await flushPromises();
    await w.get("form").trigger("submit");
    expect(noticeState.current?.text).toBe(en.customInbound.fillAll);
    expect(api.postCustomInbound).not.toHaveBeenCalled();
    closeAllNotices();
    await w.get('input[name="tag"]').setValue("home");
    await w.get('input[name="port"]').setValue("10802");
    await w.get("form").trigger("submit");
    expect(noticeState.current?.text).toBe(en.customInbound.outboundRequired);
    expect(api.postCustomInbound).not.toHaveBeenCalled();
    closeAllNotices();
    select(w, en.customInbound.outbound, "PROXY");
    await w.get("form").trigger("submit");
    expect(noticeState.current?.text).toBe(
      en.customInbound.credentialsRequired,
    );
    expect(api.postCustomInbound).not.toHaveBeenCalled();
    closeAllNotices();
    await w.get('input[name="username"]').setValue("alice");
    await w.get('input[name="password"]').setValue("secret");
    api.postCustomInbound.mockRejectedValue(new Error("port occupied"));
    await w.get("form").trigger("submit");
    await flushPromises();
    expect(noticeState.current?.text).toContain("port occupied");
    expect(w.get<HTMLInputElement>('input[name="tag"]').element.value).toBe(
      "home",
    );
  });
});
