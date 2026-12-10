// @vitest-environment happy-dom
import { afterEach, beforeEach, describe, expect, test } from "vitest";
import { enableAutoUnmount, flushPromises } from "@vue/test-utils";
import { mountWithApp } from "@/test/mount";
import { closeAllDialogs, dialogState } from "@/composables/useDialog";
import type { CustomInbound } from "@/api/types";
import SharingDialog from "@/dialogs/Sharing.vue";
import CustomInboundShareDialog from "./CustomInboundShare.vue";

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

beforeEach(() => closeAllDialogs());
afterEach(() => closeAllDialogs());

describe("the custom Shadowsocks share dialog", () => {
  test("opens the existing share dialog with an ss:// link and QR support", async () => {
    const w = mountWithApp(CustomInboundShareDialog, { props: { inbound } });
    await w.get('input[name="address"]').setValue("192.168.1.25");
    await w.get('input[name="remarks"]').setValue("home network");
    await w.get("form").trigger("submit");
    await flushPromises();

    const sharing = dialogState.stack.at(-1);
    expect(sharing?.component).toBe(SharingDialog);
    expect(sharing?.props.link).toMatch(/^ss:\/\//);
    expect(sharing?.props.link).toContain("@192.168.1.25:8388#home%20network");
    expect(sharing?.props.type).toBe("server");
    expect(w.emitted("close")).toBeTruthy();
  });

  test("shows an inline error for a share address that includes a port", async () => {
    const w = mountWithApp(CustomInboundShareDialog, { props: { inbound } });
    await w.get('input[name="address"]').setValue("192.168.1.25:8388");
    await w.get("form").trigger("submit");
    await flushPromises();

    expect(w.text()).toContain("Enter a valid IP address or hostname without a port.");
    expect(dialogState.stack).toHaveLength(0);
  });
});
