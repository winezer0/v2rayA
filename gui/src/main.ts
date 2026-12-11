import "@/pwa";
import { initializeLocale } from "@/plugins/i18n";
import { buildApp } from "@/session/boot";

void initializeLocale().then(() => buildApp().mount("#app"));
