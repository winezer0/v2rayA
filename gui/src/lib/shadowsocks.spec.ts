// @vitest-environment happy-dom
import { describe, expect, test } from "vitest";
import {
  generateShadowsocksPassword,
  shadowsocksPasswordError,
} from "./shadowsocks";

describe("Shadowsocks inbound helpers", () => {
  test("validates and generates method-sized SS2022 keys", () => {
    const key128 = generateShadowsocksPassword("2022-blake3-aes-128-gcm");
    const key256 = generateShadowsocksPassword("2022-blake3-aes-256-gcm");
    expect(globalThis.atob(key128)).toHaveLength(16);
    expect(globalThis.atob(key256)).toHaveLength(32);
    expect(shadowsocksPasswordError("2022-blake3-aes-128-gcm", key128)).toBe(
      "",
    );
    expect(shadowsocksPasswordError("2022-blake3-aes-128-gcm", key256)).toBe(
      "key",
    );
  });
});
