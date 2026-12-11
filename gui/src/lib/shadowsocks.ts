export const shadowsocksInboundMethods = [
  "aes-256-gcm",
  "aes-128-gcm",
  "chacha20-ietf-poly1305",
  "2022-blake3-aes-128-gcm",
  "2022-blake3-aes-256-gcm",
  "2022-blake3-chacha20-poly1305",
] as const;

export function shadowsocksPasswordError(
  method: string,
  password: string,
): string {
  if (!password.trim()) return "required";
  if (!(shadowsocksInboundMethods as readonly string[]).includes(method))
    return "method";
  const keyLength =
    method === "2022-blake3-aes-128-gcm"
      ? 16
      : method.startsWith("2022-blake3-")
        ? 32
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
  return globalThis.btoa(
    Array.from(bytes, (byte) => String.fromCharCode(byte)).join(""),
  );
}
