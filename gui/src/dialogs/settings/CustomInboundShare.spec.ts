// @vitest-environment happy-dom
import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";
import { enableAutoUnmount, flushPromises } from "@vue/test-utils";
import { mountWithApp } from "@/test/mount";
import { closeAllDialogs, dialogState } from "@/composables/useDialog";
import en from "@/locales/en";
import type { CustomInbound } from "@/api/types";
import SharingDialog from "@/dialogs/Sharing.vue";
import CustomInboundShareDialog from "./CustomInboundShare.vue";

const api = vi.hoisted(() => ({
  getCustomInboundPublicIP: vi.fn(),
  getCustomInboundShareAddresses: vi.fn(),
  postCustomInboundShare: vi.fn(),
}));
vi.mock("@/api", () => api);

enableAutoUnmount(afterEach);
const inbound: CustomInbound = {
  tag: "ss-home",
  protocol: "shadowsocks",
  port: 8388,
  method: "aes-256-gcm",
  udp: true,
  allowLANConn: true,
  outbound: "PROXY",
  outboundType: "direct",
  routingARules: "",
  username: "",
  password: "test-password",
};

beforeEach(() => {
  vi.resetAllMocks();
  closeAllDialogs();
  api.getCustomInboundPublicIP.mockResolvedValue({ ip: "8.8.8.8" });
  api.getCustomInboundShareAddresses.mockResolvedValue({ addresses: [] });
  api.postCustomInboundShare.mockResolvedValue({ link: "ss://encoded-config" });
});
afterEach(() => closeAllDialogs());

describe("the custom inbound share dialog", () => {
  test("shows selectable interface addresses and fills a fetched public IP", async () => {
    api.getCustomInboundShareAddresses.mockResolvedValue({
      addresses: [{ interfaceName: "eth0", ip: "192.168.1.25" }],
    });
    const w = mountWithApp(CustomInboundShareDialog, { props: { inbound } });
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
    const w = mountWithApp(CustomInboundShareDialog, { props: { inbound } });
    await flushPromises();
    await w.get(".share-address-options button").trigger("click");
    await flushPromises();

    const addressInput = w.get('input[name="address"]');
    await addressInput.setValue("proxy.example.com");
    expect((addressInput.element as HTMLInputElement).value).toBe(
      "proxy.example.com",
    );
  });

  test("requests the SS link from the server and opens the shared QR dialog", async () => {
    const w = mountWithApp(CustomInboundShareDialog, { props: { inbound } });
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

  test("shows an inline error for a share address that includes a port", async () => {
    const w = mountWithApp(CustomInboundShareDialog, { props: { inbound } });
    await w.get('input[name="address"]').setValue("192.168.1.25:8388");
    await w.get("form").trigger("submit");
    await flushPromises();

    expect(w.text()).toContain(
      "Enter a valid IP address or hostname without a port.",
    );
    expect(dialogState.stack).toHaveLength(0);
  });

  test("requests and shares a VMess link for the selected inbound", async () => {
    const vmessInbound: CustomInbound = {
      tag: "vmess-home",
      protocol: "vmess",
      port: 10809,
      allowLANConn: true,
      clientId: "26a59650-f7e4-4466-a63d-64737de720b0",
      outbound: "PROXY",
      outboundType: "direct",
      routingARules: "",
      username: "",
      password: "",
    };
    const w = mountWithApp(CustomInboundShareDialog, {
      props: { inbound: vmessInbound },
    });
    api.postCustomInboundShare.mockResolvedValue({
      link: "vmess://encoded-config",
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
    expect(w.emitted("close")).toBeTruthy();
  });
});
