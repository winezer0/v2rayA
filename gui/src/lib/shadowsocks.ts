import { Base64 } from "js-base64";

export const shadowsocksInboundMethods = [
  "aes-256-gcm",
  "aes-128-gcm",
  "chacha20-ietf-poly1305",
  "2022-blake3-aes-128-gcm",
  "2022-blake3-aes-256-gcm",
  "2022-blake3-chacha20-poly1305",
] as const;

export function shadowsocksPasswordError(method: string, password: string): string {
  if (!password.trim()) return "required";
  if (!(shadowsocksInboundMethods as readonly string[]).includes(method))
    return "method";
  const keyLength = method === "2022-blake3-aes-128-gcm" ? 16
    : method.startsWith("2022-blake3-") ? 32
    : 0;
  if (!keyLength) return "";
  try {
    const decoded = globalThis.atob(password);
    return decoded.length === keyLength && globalThis.btoa(decoded) === password
      ? ""
      : "key";
  } catch {
    return "key";
  }
}

export function generateShadowsocksPassword(method: string): string {
  if (!(shadowsocksInboundMethods as readonly string[]).includes(method))
    throw new Error("Unsupported Shadowsocks method");
  const length = method === "2022-blake3-aes-128-gcm" ? 16 : 32;
  const bytes = globalThis.crypto.getRandomValues(new Uint8Array(length));
  return globalThis.btoa(Array.from(bytes, (byte) => String.fromCharCode(byte)).join(""));
}

export function normalizeShareAddress(value: string): string {
  const address = value.trim();
  if (!address || /[\s\\/?#@%]/.test(address)) throw new Error("address");
  const unwrapped = address.startsWith("[") && address.endsWith("]")
    ? address.slice(1, -1)
    : address;
  try {
    const parsed = unwrapped.includes(":")
      ? new URL(`http://[${unwrapped}]/`)
      : new URL(`http://${unwrapped}/`);
    if (parsed.port || parsed.username || parsed.password || parsed.pathname !== "/")
      throw new Error("address");
    const hostname = parsed.hostname.replace(/^\[|\]$/g, "");
    if (!hostname) throw new Error("address");
    return hostname.includes(":") ? `[${hostname}]` : hostname;
  } catch {
    throw new Error("address");
  }
}

export function buildShadowsocksShareLink(input: {
  method: string;
  password: string;
  address: string;
  port: number;
  remarks: string;
}): string {
  if (shadowsocksPasswordError(input.method, input.password))
    throw new Error("password");
  if (!Number.isInteger(input.port) || input.port < 1 || input.port > 65535)
    throw new Error("port");
  const address = normalizeShareAddress(input.address);
  const userInfo = Base64.encode(`${input.method}:${input.password}`, true);
  const remarks = input.remarks.trim();
  return `ss://${userInfo}@${address}:${input.port}${remarks ? `#${encodeURIComponent(remarks)}` : ""}`;
}
