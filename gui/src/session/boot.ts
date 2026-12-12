import { createApp } from "vue";
import { createPinia } from "pinia";
import AppShell from "@/AppShell.vue";
import i18n from "@/plugins/i18n";
import "@/plugins/dayjs";
import { vuetify } from "@/theme";

export function initializeApiBasePath(): void {
  const legacyAddress = localStorage.getItem("backendAddress");
  // Reverse-proxy deployments serve the GUI and API under the same path prefix.
  const prefix = window.location.pathname.match(
    /^(.*)\/(?:login|setting|log|server|rule|running)?\/?$/,
  )?.[1];
  const basePath = prefix && prefix !== "/" ? prefix : "";
  // A saved token must not follow a legacy backend target to the current service.
  if (legacyAddress && legacyAddress.replace(/\/+$/, "") !== basePath)
    localStorage.removeItem("token");
  localStorage.removeItem("backendAddress");
  localStorage.setItem("apiBasePath", basePath);
}

export function buildApp() {
  initializeApiBasePath();
  return createApp(AppShell).use(createPinia()).use(vuetify).use(i18n);
}
