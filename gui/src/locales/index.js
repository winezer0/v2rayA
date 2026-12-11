import en from "./en";

const localeLoaders = {
  zh: () => import("./zh"),
  fa: () => import("./fa-ir"),
  ru: () => import("./ru"),
  pt: () => import("./pt-br"),
  ko: () => import("./ko"),
};

export const localeCodes = ["en", ...Object.keys(localeLoaders)];

export function isLocaleCode(code) {
  return code === "en" || Object.hasOwn(localeLoaders, code);
}

export async function loadLocaleMessages(code) {
  if (code === "en") return en;
  const loader = localeLoaders[code];
  if (!loader) throw new RangeError(`Unsupported locale: ${code}`);
  return (await loader()).default;
}
