// @vitest-environment happy-dom
import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";
import { DOMWrapper, flushPromises, type VueWrapper } from "@vue/test-utils";
import { defineComponent, h } from "vue";
import { VApp, VMain } from "vuetify/components";
import {
  getDnsRules,
  getCustomInbound,
  getOutbounds,
  getPorts,
  getRemoteGFWListVersion,
  getSetting,
  putSetting,
} from "@/api";
import type { Setting, VersionResponse } from "@/api/types";
import DialogHost from "@/components/hosts/DialogHost.vue";
import { closeAllDialogs } from "@/composables/useDialog";
import { useAppStore } from "@/stores/app";
import { mountWithApp } from "@/test/mount";
import SettingsView from "../SettingsView.vue";

vi.mock("@/api", () => ({
  getCustomInbound: vi.fn(),
  getSetting: vi.fn(),
  getRemoteGFWListVersion: vi.fn(),
  putSetting: vi.fn(),
  getDnsRules: vi.fn(),
  getOutbounds: vi.fn(),
  getPorts: vi.fn(),
  putDnsRules: vi.fn(),
}));

const loaded: Setting = {
  transparent: "proxy",
  transparentType: "tproxy",
  ipforward: true,
  portSharing: false,
  allowLocalHostAccess: true,
  tproxyExcludedInterfaces: "docker*,veth*",
  tunAutoRoute: true,
  tunRouteShellType: "bash",
  tunRouteShellPath: "/bin/bash",
  tunSetupScript: "ip route add default dev tun0",
  tunTeardownScript: "ip route del default dev tun0",
  tunExcludeProcesses: "firefox,chrome",
  pacMode: "gfwlist",
  pacAutoUpdateMode: "auto_update_at_intervals",
  pacAutoUpdateIntervalHour: 24,
  subscriptionAutoUpdateMode: "auto_update_at_intervals",
  subscriptionAutoUpdateIntervalHour: 12,
  proxyModeWhenSubscribe: "direct",
  tcpFastOpen: "default",
  logLevel: "info",
  nodeProbeMode: "",
  nodeProbeUrl: "",
  inboundSniffing: "http,tls",
  routeOnly: true,
  muxOn: "yes",
  mux: 8,
};

let wrapper: VueWrapper;
beforeEach(() => {
  vi.mocked(getSetting).mockResolvedValue({
    // the DNS mode is the service's, and the settings page never sends it back
    setting: { ...loaded, dnsMode: "service" },
    localGFWListVersion: "2026-09-15",
    localGeositeVersion: "",
  });
  vi.mocked(getRemoteGFWListVersion).mockResolvedValue({
    remoteGFWListVersion: "2026-09-15",
  });
  vi.mocked(putSetting).mockResolvedValue(undefined);
  vi.mocked(getDnsRules).mockResolvedValue({ rules: [] });
  vi.mocked(getCustomInbound).mockResolvedValue({ inbounds: [] });
  vi.mocked(getOutbounds).mockResolvedValue({ outbounds: ["proxy"] });
  vi.mocked(getPorts).mockResolvedValue({
    socks5: 0,
    http: 0,
    socks5WithPac: 0,
    httpWithPac: 0,
    api: { port: 0, services: [] },
    allowLANConn: false,
    localAuthentication: {
      enabled: false,
      username: "",
      passwordConfigured: false,
    },
  });
});
afterEach(() => {
  closeAllDialogs();
  wrapper?.unmount();
  vi.clearAllMocks();
});

async function mountPage() {
  wrapper = mountWithApp(
    defineComponent({
      setup: () => () =>
        h(VApp, null, () => [
          h(VMain, null, () => h(SettingsView)),
          h(DialogHost),
        ]),
    }),
  );
  useAppStore().version = {
    os: "linux",
    isRoot: true,
    tunSupported: true,
  } as VersionResponse;
  await flushPromises();
}

async function choose(label: string, option: string) {
  await wrapper.get(`button[aria-label^="${label}:"]`).trigger("click");
  await flushPromises();
  const item = [...document.querySelectorAll('[role="menuitemradio"]')].find(
    (entry) => entry.textContent?.trim() === option,
  );
  expect(item, `${label}: ${option}`).toBeDefined();
  await new DOMWrapper(item!).trigger("click");
  await flushPromises();
}

async function toggle(label: string, value: boolean) {
  await wrapper.get(`input[aria-label="${label}"]`).setValue(value);
  await flushPromises();
}

describe("settings list", () => {
  test("keeps built-in inbound controls in their own card before custom inbounds", async () => {
    await mountPage();
    const sections = wrapper.findAll(".v-list");
    const section = (title: string) =>
      sections.find((list) =>
        list.find(".v-list-subheader").text().includes(title),
      );
    const proxy = section("Proxy");
    const localBasicInbound = section("Local Basic Inbound");
    const inboundConfig = section("Custom Inbound Configuration");
    const traffic = section("Traffic");
    const core = section("Core");
    const more = section("More");

    const settingTitles = (list: typeof proxy) =>
      list?.findAll(".v-list-item-title").map((row) => row.text());

    expect(settingTitles(proxy)).toContain("Transparent Proxy/System Proxy");
    expect(settingTitles(proxy)).toContain("IP Forward");
    expect(settingTitles(proxy)).not.toContain(
      "Allow listening on all network interfaces",
    );
    expect(settingTitles(proxy)).not.toContain("Allow access to this device");
    expect(settingTitles(proxy)).not.toContain("Ports and authentication");
    expect(settingTitles(localBasicInbound)).toContain(
      "Allow listening on all network interfaces",
    );
    expect(settingTitles(localBasicInbound)).toContain(
      "Allow access to this device",
    );
    expect(settingTitles(localBasicInbound)).toContain(
      "Ports and authentication",
    );
    expect(settingTitles(proxy)).not.toContain("Additional Custom Inbounds");
    expect(settingTitles(inboundConfig)).toContain(
      "Additional Custom Inbounds",
    );
    expect(sections.indexOf(localBasicInbound!)).toBe(
      sections.indexOf(proxy!) + 1,
    );
    expect(sections.indexOf(inboundConfig!)).toBe(
      sections.indexOf(localBasicInbound!) + 1,
    );
    expect(sections.indexOf(traffic!)).toBe(
      sections.indexOf(inboundConfig!) + 1,
    );
    expect(settingTitles(more)).not.toContain("Local Basic Inbound");
    expect(settingTitles(more)).not.toContain("Additional Custom Inbounds");
    expect(settingTitles(core)).not.toContain("Log Level");
    expect(settingTitles(more)).toContain("Log Level");
    const coreTitles = settingTitles(core)!;
    expect(coreTitles.indexOf("TCP Fast Open")).toBe(
      coreTitles.indexOf("Multiplex") - 1,
    );
  });

  test("edits settings through the list and preserves the save request contract", async () => {
    await mountPage();
    await choose("Log Level", "Debug");
    await wrapper
      .get('input[aria-label="Update GFWList Regularly (Unit: hour)"]')
      .setValue("48");
    await wrapper.get('input[aria-label="Concurrency"]').setValue("16");
    // Built-in inbound controls share the settings page's save action.
    await toggle("Allow listening on all network interfaces", true);
    await toggle("Allow access to this device", false);
    await choose("Transparent Proxy/System Proxy", "Off");
    expect(
      wrapper.find('input[aria-label="Excluded Interface Prefixes"]').exists(),
    ).toBe(false);
    await wrapper.get('button[type="submit"]').trigger("click");
    await flushPromises();
    expect(putSetting).toHaveBeenCalledExactlyOnceWith(
      {
        ...loaded,
        transparent: "close",
        portSharing: true,
        allowLocalHostAccess: false,
        logLevel: "debug",
        pacAutoUpdateIntervalHour: 48,
        mux: 16,
      },
      { signal: expect.any(AbortSignal) },
    );
  });

  test("saves a global proxy check URL and rejects invalid URLs", async () => {
    await mountPage();
    await choose("Node check mode", "Through proxy");
    const input = wrapper.get('input[aria-label="Test URL"]');
    await input.setValue("file:///tmp/test");
    await wrapper.get('button[type="submit"]').trigger("click");
    await flushPromises();
    expect(putSetting).not.toHaveBeenCalled();
    await input.setValue("https://example.com/probe");
    await wrapper.get('button[type="submit"]').trigger("click");
    await flushPromises();
    expect(putSetting).toHaveBeenCalledWith(
      expect.objectContaining({
        nodeProbeMode: "proxy",
        nodeProbeUrl: "https://example.com/probe",
      }),
      expect.anything(),
    );
  });

  test("keeps the custom URL when switching modes and accepts the default", async () => {
    await mountPage();
    expect(wrapper.find('input[aria-label="Test URL"]').exists()).toBe(false);
    await choose("Node check mode", "Through proxy");
    await wrapper
      .get('input[aria-label="Test URL"]')
      .setValue("https://example.com/probe");
    await choose("Node check mode", "To server");
    expect(wrapper.find('input[aria-label="Test URL"]').exists()).toBe(false);
    await choose("Node check mode", "Through proxy");
    expect(
      (wrapper.get('input[aria-label="Test URL"]').element as HTMLInputElement)
        .value,
    ).toBe("https://example.com/probe");
    await wrapper.get('input[aria-label="Test URL"]').setValue("");
    await wrapper.get('button[type="submit"]').trigger("click");
    await flushPromises();
    expect(putSetting).toHaveBeenCalledWith(
      expect.objectContaining({ nodeProbeMode: "proxy", nodeProbeUrl: "" }),
      expect.anything(),
    );
  });

  test("shows dependent rows and blocks saving invalid intervals", async () => {
    await mountPage();
    await choose("Sniffing", "Off");
    expect(wrapper.find('input[aria-label="RouteOnly"]').exists()).toBe(false);
    expect(wrapper.text()).not.toContain("Domains Excluded");
    await toggle("Multiplex", false);
    expect(wrapper.find('input[aria-label="Concurrency"]').exists()).toBe(
      false,
    );
    await wrapper
      .get('input[aria-label="Update GFWList Regularly (Unit: hour)"]')
      .setValue("0");
    await wrapper.get('button[type="submit"]').trigger("click");
    await flushPromises();
    expect(putSetting).not.toHaveBeenCalled();
    expect(wrapper.text()).toContain("Required");
    await wrapper
      .get('input[aria-label="Update GFWList Regularly (Unit: hour)"]')
      .setValue("12");
    await wrapper.get('button[type="submit"]').trigger("click");
    await flushPromises();
    expect(putSetting).toHaveBeenCalledOnce();
  });

  test("leaves the DNS mode to the DNS settings dialog", async () => {
    await mountPage();
    // the proxy section carries no DNS decision of its own; only the row that
    // opens the dialog mentions DNS
    expect(wrapper.findAll('button[aria-label*="DNS"]')).toHaveLength(0);
    const row = wrapper
      .findAll(".v-list-item")
      .find((item) => item.text().startsWith("DNS Settings"));
    expect(row).toBeDefined();
    await row!.trigger("click");
    await flushPromises();
    await vi.waitFor(() =>
      expect(document.querySelector('[role="dialog"]')).not.toBeNull(),
    );
    const dialog = new DOMWrapper(document.querySelector('[role="dialog"]')!);
    expect(
      dialog.findAllComponents({ name: "VSelect" })[0].props("modelValue"),
    ).toBe("service");
    closeAllDialogs();
    await toggle("Allow listening on all network interfaces", true);
    await wrapper.get('button[type="submit"]').trigger("click");
    await flushPromises();
    // a stale mode here would put back the decision the dialog has moved
    expect(putSetting).toHaveBeenCalledExactlyOnceWith(
      expect.objectContaining({ portSharing: true }),
      { signal: expect.any(AbortSignal) },
    );
    const body = vi.mocked(putSetting).mock.calls[0][0];
    expect(body).not.toHaveProperty("dnsMode");
    expect(body).not.toHaveProperty("dnsHijack");
  });

  test("opens the existing About content as a dismissible dialog", async () => {
    await mountPage();
    const about = wrapper
      .findAll(".v-list-item")
      .find((row) => row.find(".v-list-item-title").text() === "About");
    await about!.trigger("click");
    await flushPromises();
    await vi.waitFor(() =>
      expect(document.querySelector('[role="dialog"]')).not.toBeNull(),
    );
    const dialog = new DOMWrapper(document.querySelector('[role="dialog"]')!);
    expect(dialog.text()).toContain("Founded by @mzz2017");
    expect(dialog.find('a[href$="/discussions"]').exists()).toBe(true);
    const close = dialog
      .findAll("button")
      .find((button) => button.text() === "Close");
    await close!.trigger("click");
    await flushPromises();
    expect(document.querySelector('[role="dialog"]')).toBeNull();
  });

  test("shows the standard GeoSite date without treating it as a GFWList version", async () => {
    vi.mocked(getSetting).mockResolvedValue({
      setting: { ...loaded },
      localGFWListVersion: "",
      localGeositeVersion: "2026-09-16",
    });
    vi.mocked(getRemoteGFWListVersion).mockResolvedValue({
      remoteGFWListVersion: "2026-09-15",
    });
    await mountPage();
    expect(wrapper.text()).toContain("Local: 2026-09-16 (geosite)");
    expect(wrapper.text()).not.toContain(
      "Based on modified time of file which sometimes is after latest version online.",
    );
  });
});
