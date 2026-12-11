// @vitest-environment happy-dom
import { afterEach, describe, expect, test } from "vitest";
import { createI18n } from "vue-i18n";
import en from "@/locales/en";
import { vuetify } from "@/theme";
import { applyLanguage, loadLanguage } from "./i18n";

const composer = createI18n({ legacy: false, locale: "en", messages: { en } });

describe("lazy locale loading", () => {
  afterEach(async () => {
    applyLanguage(await loadLanguage("en"), composer.global);
  });

  test("loads the selected app and Vuetify messages before switching", async () => {
    expect(composer.global.availableLocales).toEqual(["en"]);

    const loaded = await loadLanguage("zh");
    expect(loaded.messages.common.about).toBe("关于");

    applyLanguage(loaded, composer.global);

    expect(composer.global.locale.value).toBe("zh");
    expect(composer.global.t("common.about")).toBe("关于");
    expect(document.documentElement.lang).toBe("zh");
    expect(vuetify.locale.current.value).toBe("zhHans");
    expect(vuetify.locale.messages.value.zhHans).toBeDefined();
  });
});
