export function normalizeShareAddress(value: string): string {
  const address = value.trim();
  if (!address || /[\s\\/?#@%]/.test(address)) throw new Error("address");
  const unwrapped =
    address.startsWith("[") && address.endsWith("]")
      ? address.slice(1, -1)
      : address;
  try {
    const parsed = unwrapped.includes(":")
      ? new URL(`http://[${unwrapped}]/`)
      : new URL(`http://${unwrapped}/`);
    if (
      parsed.port ||
      parsed.username ||
      parsed.password ||
      parsed.pathname !== "/"
    )
      throw new Error("address");
    const hostname = parsed.hostname.replace(/^\[|\]$/g, "");
    if (!hostname) throw new Error("address");
    return hostname.includes(":") ? `[${hostname}]` : hostname;
  } catch {
    throw new Error("address");
  }
}
