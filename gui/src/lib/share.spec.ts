import { describe, expect, test } from "vitest";
import { normalizeShareAddress } from "./share";

describe("share address normalization", () => {
  test.each([
    ["  proxy.example.com  ", "proxy.example.com"],
    ["192.168.1.10", "192.168.1.10"],
    ["2001:db8::1", "[2001:db8::1]"],
    ["[2001:db8::1]", "[2001:db8::1]"],
  ])("normalizes %s", (input, expected) => {
    expect(normalizeShareAddress(input)).toBe(expected);
  });

  test.each([
    "",
    "proxy.example.com:8388",
    "https://proxy.example.com",
    "bad host.example",
  ])("rejects invalid address %s", (input) => {
    expect(() => normalizeShareAddress(input)).toThrow("address");
  });
});
