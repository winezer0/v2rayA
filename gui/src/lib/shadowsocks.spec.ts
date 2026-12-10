// @vitest-environment happy-dom
import { describe, expect, test } from "vitest";
import { Base64 } from "js-base64";
import {
  buildShadowsocksShareLink,
  generateShadowsocksPassword,
  shadowsocksPasswordError,
} from "./shadowsocks";

describe("Shadowsocks inbound helpers", () => {
  test("builds a SIP002 link from method, password, address, port and remark", () => {
    const link = buildShadowsocksShareLink({
      method: "aes-256-gcm",
      password: "test password",
      address: "proxy.example.com",
      port: 8388,
      remarks: "home ss",
    });
    expect(link).toBe(
      `ss://${Base64.encode("aes-256-gcm:test password", true)}@proxy.example.com:8388#home%20ss`,
    );
  });

  test("brackets IPv6 addresses and rejects an address that already includes a port", () => {
    const input = {
      method: "aes-128-gcm",
      password: "test",
      address: "2001:db8::1",
      port: 8388,
      remarks: "",
    };
    expect(buildShadowsocksShareLink(input)).toContain("@[2001:db8::1]:8388");
    expect(() => buildShadowsocksShareLink({ ...input, address: "proxy.example.com:8388" }))
      .toThrow("address");
  });

  test("validates and generates method-sized SS2022 keys", () => {
    const key128 = generateShadowsocksPassword("2022-blake3-aes-128-gcm");
    const key256 = generateShadowsocksPassword("2022-blake3-aes-256-gcm");
    expect(globalThis.atob(key128)).toHaveLength(16);
    expect(globalThis.atob(key256)).toHaveLength(32);
    expect(shadowsocksPasswordError("2022-blake3-aes-128-gcm", key128)).toBe("");
    expect(shadowsocksPasswordError("2022-blake3-aes-128-gcm", key256)).toBe("key");
  });
});
