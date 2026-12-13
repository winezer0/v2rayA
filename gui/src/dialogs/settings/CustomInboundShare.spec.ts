// @vitest-environment happy-dom
import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";
import { enableAutoUnmount, flushPromises } from "@vue/test-utils";
import { mountWithApp } from "@/test/mount";
import { closeAllDialogs, dialogState } from "@/composables/useDialog";
import en from "@/locales/en";
import type { InboundShareTarget } from "@/api/types";
import SharingDialog from "@/dialogs/Sharing.vue";
import CustomInboundShareDialog from "./CustomInboundShare.vue";

const api = vi.hoisted(() => ({
  getCustomInboundPublicIP: vi.fn(),
  getCustomInboundShareAddresses: vi.fn(),
  postCustomInboundShare: vi.fn(),
  postLocalInboundShare: vi.fn(),
}));
vi.mock("@/api", () => api);

enableAutoUnmount(afterEach);
const ssTarget: InboundShareTarget = {
  kind: "custom",
  tag: "ss-home",
  name: "ss-home",
  protocol: "shadowsocks",
  port: 8388,
  allowLANConn: true,
  credentialsIncluded: true,
};
const vmessTarget: InboundShareTarget = {
  kind: "custom",
  tag: "vmess-home",
  name: "vmess-home",
  protocol: "vmess",
  port: 10809,
  allowLANConn: true,
  credentialsIncluded: true,
};

beforeEach(() => {
  vi.resetAllMocks();
  closeAllDialogs();
  api.getCustomInboundPublicIP.mockResolvedValue({ ip: "8.8.8.8" });
  api.getCustomInboundShareAddresses.mockResolvedValue({ addresses: [] });
  api.postCustomInboundShare.mockResolvedValue({ link: "ss://encoded-config" });
  api.postLocalInboundShare.mockResolvedValue({
    link: "socks5://alice:secret@proxy.example.com:20170",
  });
});
afterEach(() => closeAllDialogs());

describe("the inbound share dialog", () => {
  test("shows selectable interface addresses and fills a fetched public IP", async () => {
    api.getCustomInboundShareAddresses.mockResolvedValue({
      addresses: [{ interfaceName: "eth0", ip: "192.168.1.25" }],
    });
    const w = mountWithApp(CustomInboundShareDialog, {
      props: { target: ssTarget },
    });
    await flushPromises();

    const options = w.findAll(".share-address-options button");
    expect(options.map((option) => option.text().trim())).toEqual([
      en.customInbound.fetchPublicIP,
      "eth0 · 192.168.1.25",
    ]);

    await options[1].trigger("click");
    expect(
      (w.get('input[name="address"]').element as HTMLInputElement).value,
    ).toBe("192.168.1.25");

    await options[0].trigger("click");
    await flushPromises();
    expect(api.getCustomInboundPublicIP).toHaveBeenCalledOnce();
    expect(
      (w.get('input[name="address"]').element as HTMLInputElement).value,
    ).toBe("8.8.8.8");
  });

  test("keeps manual address entry available when public IP lookup fails", async () => {
    api.getCustomInboundPublicIP.mockRejectedValue(new Error("offline"));
    const w = mountWithApp(CustomInboundShareDialog, {
      props: { target: ssTarget },
    });
    await flushPromises();
    await w.get(".share-address-options button").trigger("click");
    await flushPromises();

    const addressInput = w.get('input[name="address"]');
    await addressInput.setValue("proxy.example.com");
    expect((addressInput.element as HTMLInputElement).value).toBe(
      "proxy.example.com",
    );
  });

  test("requests a custom SS link and opens the shared QR dialog", async () => {
    const w = mountWithApp(CustomInboundShareDialog, {
      props: { target: ssTarget },
    });
    await w.get('input[name="address"]').setValue("192.168.1.25");
    await w.get('input[name="remarks"]').setValue("home network");
    await w.get("form").trigger("submit");
    await flushPromises();

    expect(api.postCustomInboundShare).toHaveBeenCalledWith({
      tag: "ss-home",
      address: "192.168.1.25",
      remarks: "home network",
    });
    const sharing = dialogState.stack.at(-1);
    expect(sharing?.component).toBe(SharingDialog);
    expect(sharing?.props.link).toBe("ss://encoded-config");
    expect(sharing?.props.type).toBe("server");
    expect(w.emitted("close")).toBeTruthy();
  });

  test.each([
    ["socks", "socks5://encoded-config", en.customInbound.shareSocksTitle],
    ["http", "http-proxy://encoded-config", en.customInbound.shareHttpTitle],
  ] as const)(
    "shares custom %s and warns that credentials are included",
    async (protocol, link, title) => {
      const target: InboundShareTarget = {
        kind: "custom",
        tag: `${protocol}-home`,
        name: `${protocol}-home`,
        protocol,
        port: 1080,
        allowLANConn: false,
        credentialsIncluded: true,
      };
      api.postCustomInboundShare.mockResolvedValue({ link });
      const w = mountWithApp(CustomInboundShareDialog, { props: { target } });
      expect(w.text()).toContain(en.customInbound.shareCredentialsWarning);
      expect(w.text()).toContain(en.customInbound.shareLoopbackOnly);
      await w.get('input[name="address"]').setValue("proxy.example.com");
      await w.get("form").trigger("submit");
      await flushPromises();

      expect(api.postCustomInboundShare).toHaveBeenCalledWith({
        tag: `${protocol}-home`,
        address: "proxy.example.com",
        remarks: `${protocol}-home`,
      });
      expect(dialogState.stack.at(-1)?.props).toMatchObject({ title, link });
    },
  );

  test("shares a built-in listener without sending credentials to the browser", async () => {
    const target: InboundShareTarget = {
      kind: "local",
      target: "socks5WithPac",
      name: "SOCKS5 (with rules)",
      protocol: "socks",
      port: 20170,
      allowLANConn: true,
      credentialsIncluded: true,
    };
    const w = mountWithApp(CustomInboundShareDialog, { props: { target } });
    await w.get('input[name="address"]').setValue("[2001:db8::1]");
    await w.get("form").trigger("submit");
    await flushPromises();

    expect(api.postLocalInboundShare).toHaveBeenCalledWith({
      target: "socks5WithPac",
      address: "[2001:db8::1]",
      remarks: "SOCKS5 (with rules)",
    });
    expect(api.postCustomInboundShare).not.toHaveBeenCalled();
    expect(dialogState.stack.at(-1)?.props).toMatchObject({
      title: en.customInbound.shareSocksTitle,
      type: "server",
    });
  });

  test("does not create a share link for an address that includes a port", async () => {
    const w = mountWithApp(CustomInboundShareDialog, {
      props: { target: ssTarget },
    });
    await w.get('input[name="address"]').setValue("192.168.1.25:8388");
    await w.get("form").trigger("submit");
    await flushPromises();

    expect(w.text()).toContain(en.customInbound.shareAddressInvalid);
    expect(dialogState.stack).toHaveLength(0);
  });

  test("requests and shares a VMess link for the selected inbound", async () => {
    api.postCustomInboundShare.mockResolvedValue({
      link: "vmess://encoded-config",
    });
    const w = mountWithApp(CustomInboundShareDialog, {
      props: { target: vmessTarget },
    });
    await w.get('input[name="address"]').setValue("2001:db8::1");
    await w.get('input[name="remarks"]').setValue("home VMess");
    await w.get("form").trigger("submit");
    await flushPromises();

    expect(api.postCustomInboundShare).toHaveBeenCalledWith({
      tag: "vmess-home",
      address: "[2001:db8::1]",
      remarks: "home VMess",
    });
    expect(dialogState.stack.at(-1)?.props).toMatchObject({
      title: en.customInbound.shareVMessTitle,
      link: "vmess://encoded-config",
      type: "server",
    });
  });
});
