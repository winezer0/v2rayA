// @vitest-environment happy-dom
import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";
import { flushPromises } from "@vue/test-utils";
import { defineComponent, h } from "vue";
import { VApp, VMain } from "vuetify/components";
import {
  deleteCustomInbound,
  getCustomInbound,
  getCustomInboundShareAddresses,
  getOutbounds,
  postCustomInbound,
} from "@/api";
import type { CustomInbound } from "@/api/types";
import DialogHost from "@/components/hosts/DialogHost.vue";
import {
  closeAllDialogs,
  closeDialog,
  dialogState,
} from "@/composables/useDialog";
import { mountWithApp } from "@/test/mount";
import en from "@/locales/en";
import CustomInboundConfigCard from "./CustomInboundConfigCard.vue";

vi.mock("@/api", async (importOriginal) => ({
  ...(await importOriginal<typeof import("@/api")>()),
  deleteCustomInbound: vi.fn(),
  getCustomInbound: vi.fn(),
  getCustomInboundShareAddresses: vi.fn(),
  getOutbounds: vi.fn(),
  postCustomInbound: vi.fn(),
  putCustomInbound: vi.fn(),
}));

const vmess: CustomInbound = {
  tag: "vmess-home",
  protocol: "vmess",
  port: 2027,
  clientId: "26a59650-f7e4-4466-a63d-64737de720b0",
  allowLANConn: true,
  outbound: "proxy",
  outboundType: "direct",
  routingARules: "",
  username: "",
  password: "",
};
const shadowsocks: CustomInbound = {
  tag: "ss-home",
  protocol: "shadowsocks",
  port: 2028,
  method: "aes-256-gcm",
  udp: true,
  outbound: "proxy",
  outboundType: "direct",
  routingARules: "",
  username: "",
  password: "secret",
};
const added: CustomInbound = {
  tag: "socks-home",
  protocol: "socks",
  port: 2029,
  outbound: "proxy",
  outboundType: "direct",
  routingARules: "",
  username: "alice",
  password: "secret",
};
const legacySocks: CustomInbound = {
  tag: "legacy-socks",
  protocol: "socks",
  port: 2030,
  allowLANConn: true,
  outbound: "proxy",
  outboundType: "direct",
  routingARules: "",
  username: "",
  password: "",
};

let wrapper: ReturnType<typeof mountWithApp>;
function mountCard() {
  wrapper = mountWithApp(
    defineComponent({
      setup: () => () =>
        h(VApp, null, () => [
          h(VMain, null, () => h(CustomInboundConfigCard)),
          h(DialogHost),
        ]),
    }),
  );
}

beforeEach(() => {
  vi.resetAllMocks();
  closeAllDialogs();
  vi.mocked(getCustomInbound).mockResolvedValue({
    inbounds: [vmess, shadowsocks],
  });
  vi.mocked(getCustomInboundShareAddresses).mockResolvedValue({
    addresses: [],
  });
  vi.mocked(getOutbounds).mockResolvedValue({ outbounds: ["proxy"] });
  vi.mocked(postCustomInbound).mockResolvedValue(undefined);
  vi.mocked(deleteCustomInbound).mockResolvedValue({
    inbounds: [shadowsocks],
  });
});

afterEach(() => {
  closeAllDialogs();
  wrapper?.unmount();
});

describe("custom inbound configuration card", () => {
  test("shows inbound details and retains the share and delete actions", async () => {
    vi.mocked(getCustomInbound).mockResolvedValue({
      inbounds: [vmess, shadowsocks, added, legacySocks],
    });
    mountCard();
    await flushPromises();

    expect(getCustomInbound).toHaveBeenCalledOnce();
    expect(wrapper.text()).toContain("vmess-home");
    expect(wrapper.text()).toContain("2027");
    expect(wrapper.text()).toContain(en.customInbound.lanAuthRequired);
    expect(wrapper.text()).toContain("VMess");
    expect(wrapper.text()).toContain("ss-home");
    expect(wrapper.text()).toContain("aes-256-gcm");
    expect(
      wrapper
        .find(`button[aria-label="${en.customInbound.share}: vmess-home"]`)
        .exists(),
    ).toBe(true);
    expect(
      wrapper
        .find(`button[aria-label="${en.operations.delete}: vmess-home"]`)
        .exists(),
    ).toBe(true);
    expect(
      wrapper
        .find(`button[aria-label="${en.customInbound.edit}: vmess-home"]`)
        .exists(),
    ).toBe(true);
    expect(
      wrapper
        .find(`button[aria-label="${en.customInbound.share}: socks-home"]`)
        .exists(),
    ).toBe(true);

    await wrapper
      .get(`button[aria-label="${en.customInbound.share}: vmess-home"]`)
      .trigger("click");
    expect(dialogState.stack.at(-1)?.component.name).toBe(
      "CustomInboundShareDialog",
    );
    expect(dialogState.stack.at(-1)?.props.target).toMatchObject({
      kind: "custom",
      tag: vmess.tag,
      protocol: "vmess",
      port: vmess.port,
      credentialsIncluded: true,
    });
  });

  test("opens the selected inbound in edit mode", async () => {
    mountCard();
    await flushPromises();

    await wrapper
      .get(`button[aria-label="${en.customInbound.edit}: ss-home"]`)
      .trigger("click");
    await vi.waitFor(() => expect(dialogState.stack).toHaveLength(1));

    expect(dialogState.stack.at(-1)?.component.name).toBe(
      "CustomInboundDialog",
    );
    expect(dialogState.stack.at(-1)?.props.inbound).toEqual(shadowsocks);
    expect(document.body.textContent).toContain(en.customInbound.editTitle);
  });

  test("opens an add-only form from the first row and refreshes after success", async () => {
    vi.mocked(getCustomInbound)
      .mockResolvedValueOnce({ inbounds: [] })
      .mockResolvedValueOnce({ inbounds: [added] });
    mountCard();
    await flushPromises();
    expect(wrapper.text()).toContain(en.customInbound.empty);

    await wrapper.get(".setting-row").trigger("click");
    await flushPromises();
    await vi.waitFor(() => expect(dialogState.stack).toHaveLength(1));
    expect(document.body.textContent).toContain(en.customInbound.addNew);
    expect(document.body.querySelector(".inbound-list")).toBeNull();
    expect(getOutbounds).toHaveBeenCalledOnce();

    closeDialog(dialogState.stack.at(-1)!.id, true);
    await flushPromises();
    expect(getCustomInbound).toHaveBeenCalledTimes(2);
    expect(wrapper.text()).toContain("socks-home");
  });

  test("confirms deletion and replaces the card rows with the API response", async () => {
    mountCard();
    await flushPromises();

    await wrapper
      .get(`button[aria-label="${en.operations.delete}: vmess-home"]`)
      .trigger("click");
    expect(dialogState.stack.at(-1)?.props.message).toContain("vmess-home");
    closeDialog(dialogState.stack.at(-1)!.id, false);
    await flushPromises();
    expect(deleteCustomInbound).not.toHaveBeenCalled();

    await wrapper
      .get(`button[aria-label="${en.operations.delete}: vmess-home"]`)
      .trigger("click");
    closeDialog(dialogState.stack.at(-1)!.id, true);
    await flushPromises();
    expect(deleteCustomInbound).toHaveBeenCalledWith({ tag: "vmess-home" });
    expect(wrapper.text()).not.toContain("vmess-home");
    expect(wrapper.text()).toContain("ss-home");
  });
});
