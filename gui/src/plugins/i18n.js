import { createI18n } from "vue-i18n";
import en from "../locales/en";
import { isLocaleCode, loadLocaleMessages } from "../locales";
import { activateVuetifyLocale, loadVuetifyLocale } from "@/theme";

function preferredLocale() {
  const stored =
    typeof localStorage === "undefined" ? "" : localStorage.getItem("_lang");
  if (stored && isLocaleCode(stored)) return stored;

  for (const language of window.navigator.languages ?? []) {
    const code = language.split("-")[0].toLowerCase();
    if (isLocaleCode(code)) return code;
  }
  return "en";
}

const initialLocale = preferredLocale();

// Composition mode: components use $t through the global injection, and
// scripts use i18n.global. Plurals are t(key, n); $tc is gone.
// Russian counts in three forms: 1 (не 11), 2–4 (не 12–14), the rest;
// the other locales use vue-i18n's default two or three choices.
const russian = (choice, choicesLength) => {
  if (choicesLength < 3) return choice === 1 ? 0 : 1;
  const mod10 = choice % 10;
  const mod100 = choice % 100;
  if (mod10 === 1 && mod100 !== 11) return 0;
  if (mod10 >= 2 && mod10 <= 4 && (mod100 < 12 || mod100 > 14)) return 1;
  return 2;
};

const i18n = createI18n({
  locale: initialLocale,
  messages: { en },
  fallbackLocale: "en",
  legacy: false,
  pluralRules: { ru: russian },
});

export async function loadLanguage(code) {
  const locale = isLocaleCode(code) ? code : "en";
  const [messages, vuetifyLocale] = await Promise.all([
    loadLocaleMessages(locale),
    loadVuetifyLocale(locale),
  ]);
  return { locale, messages, vuetifyLocale };
}

export function applyLanguage(loaded, composer) {
  composer.setLocaleMessage(loaded.locale, loaded.messages);
  composer.locale.value = loaded.locale;
  activateVuetifyLocale(loaded.vuetifyLocale);
  document.documentElement.lang = loaded.locale;
}

export async function initializeLocale() {
  try {
    applyLanguage(await loadLanguage(initialLocale), i18n.global);
  } catch (error) {
    console.error(
      `Could not load ${initialLocale} translations; using English.`,
      error,
    );
    applyLanguage(await loadLanguage("en"), i18n.global);
  }
}

export default i18n;
