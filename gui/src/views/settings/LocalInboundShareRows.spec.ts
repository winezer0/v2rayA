// @vitest-environment happy-dom
import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";
import { flushPromises } from "@vue/test-utils";
import { defineComponent, h } from "vue";
import { VApp, VMain } from "vuetify/components";
import { getCustomInboundShareAddresses, getPorts } from "@/api";
import DialogHost from "@/components/hosts/DialogHost.vue";
import { closeAllDialogs, dialogState } from "@/composables/useDialog";
import { mountWithApp } from "@/test/mount";
import en from "@/locales/en";
import LocalInboundShareRows from "./LocalInboundShareRows.vue";

vi.mock("@/api", async (importOriginal) => ({
  ...(await importOriginal<typeof import("@/api")>()),
  getCustomInboundShareAddresses: vi.fn(),
  getPorts: vi.fn(),
}));

let wrapper: ReturnType<typeof mountWithApp>;
function mountRows() {
  wrapper = mountWithApp(
    defineComponent({
      setup: () => () =>
        h(VApp, null, () => [
          h(VMain, null, () => h(LocalInboundShareRows)),
          h(DialogHost),
        ]),
    }),
  );
}

beforeEach(() => {
  vi.resetAllMocks();
  closeAllDialogs();
  vi.mocked(getPorts).mockResolvedValue({
    socks5: 20170,
    http: 20171,
    socks5WithPac: 0,
    httpWithPac: 20172,
    api: { port: 20173, services: [] },
    localAuthentication: {
      enabled: true,
      username: "local-user",
      passwordConfigured: true,
    },
    allowLANConn: true,
  });
  vi.mocked(getCustomInboundShareAddresses).mockResolvedValue({
    addresses: [],
  });
});

afterEach(() => {
  closeAllDialogs();
  wrapper?.unmount();
});

describe("built-in inbound share rows", () => {
  test("lists only enabled proxy listeners and opens the shared dialog", async () => {
    mountRows();
    await flushPromises();

    expect(getPorts).toHaveBeenCalledOnce();
    expect(wrapper.text()).toContain(en.customInbound.localSocks);
    expect(wrapper.text()).toContain(en.customInbound.localHttp);
    expect(wrapper.text()).toContain(en.customInbound.localHttpWithRules);
    expect(wrapper.text()).not.toContain(en.customInbound.localSocksWithRules);
    expect(wrapper.text()).toContain(en.customInbound.shareAuthEnabled);

    await wrapper
      .get(
        `button[aria-label="${en.customInbound.share}: ${en.customInbound.localSocks}"]`,
      )
      .trigger("click");
    expect(dialogState.stack.at(-1)?.component.name).toBe(
      "CustomInboundShareDialog",
    );
    expect(dialogState.stack.at(-1)?.props.target).toMatchObject({
      kind: "local",
      target: "socks5",
      port: 20170,
      allowLANConn: true,
      credentialsIncluded: true,
    });
    expect(dialogState.stack.at(-1)?.props.target).not.toHaveProperty(
      "password",
    );
  });

  test("labels listeners without credentials and keeps disabled ports hidden", async () => {
    vi.mocked(getPorts).mockResolvedValue({
      socks5: 0,
      http: 20171,
      socks5WithPac: 0,
      httpWithPac: 0,
      api: { port: 0, services: [] },
      localAuthentication: {
        enabled: false,
        username: "",
        passwordConfigured: false,
      },
      allowLANConn: false,
    });
    mountRows();
    await flushPromises();

    expect(wrapper.text()).toContain(en.customInbound.localHttp);
    expect(wrapper.text()).toContain(en.customInbound.shareNoAuth);
    expect(wrapper.text()).not.toContain(en.customInbound.localSocks);
    expect(wrapper.text()).not.toContain(en.customInbound.localHttpWithRules);
  });
});
