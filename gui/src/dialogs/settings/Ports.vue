<script setup lang="ts">
import { computed, onMounted, reactive, ref } from "vue";
import { useI18n } from "vue-i18n";
import { getPorts, putPorts } from "@/api";
import { errorText } from "@/api/errors";
import { useNotify } from "@/composables";
import DocsLink from "@/components/DocsLink.vue";
import { useAppStore } from "@/stores/app";

defineOptions({ name: "PortsDialog" });
const emit = defineEmits<{ close: [saved?: boolean] }>();
const { t } = useI18n();
const store = useAppStore();
const notify = useNotify();
const ports = reactive({
  socks5: "20170",
  http: "20171",
  socks5WithPac: "0",
  httpWithPac: "20172",
  api: "0",
});
const services = ref<string[]>(["LoggerService"]);
const inboundOptionsSupported = ref(false);
const allowLocalHostAccess = ref(true);
const localAuthentication = reactive({
  enabled: false,
  username: "",
  password: "",
  passwordConfigured: false,
  clearPassword: false,
});
const supportedServices = ["HandlerService", "LoggerService", "StatsService"];
const loading = ref(true);
const backendReady = ref(false);
const saving = ref(false);
const loadError = ref("");
const fields = [
  {
    key: "socks5",
    label: "customAddressPort.portSocks5",
    placeholder: "20170",
  },
  { key: "http", label: "customAddressPort.portHttp", placeholder: "20171" },
  {
    key: "socks5WithPac",
    label: "customAddressPort.portSocks5WithPac",
    placeholder: "0",
  },
  {
    key: "httpWithPac",
    label: "customAddressPort.portHttpWithPac",
    placeholder: "20172",
  },
  { key: "api", label: "customAddressPort.portApi", placeholder: "0" },
] as const;
const messages = computed(() =>
  [
    ...(store.docker
      ? [t("customAddressPort.messages.1"), t("customAddressPort.messages.2")]
      : [t("customAddressPort.messages.0")]),
    t("customAddressPort.messages.3"),
  ].map((message) => message.replace(/<[^>]*>/g, "")),
);

onMounted(async () => {
  try {
    const res = await getPorts();
    for (const { key } of fields) {
      ports[key] = String(key === "api" ? res.api.port : res[key]);
    }
    services.value = res.api.services ?? [];
    if (
      res.localAuthentication !== undefined &&
      res.allowLocalHostAccess !== undefined
    ) {
      inboundOptionsSupported.value = true;
      allowLocalHostAccess.value = res.allowLocalHostAccess;
      localAuthentication.enabled = res.localAuthentication.enabled;
      localAuthentication.username = res.localAuthentication.username;
      localAuthentication.passwordConfigured =
        res.localAuthentication.passwordConfigured;
    }
    backendReady.value = true;
  } catch (err) {
    loadError.value = t("customAddressPort.saveFailed", {
      message: errorText(err),
    });
    notify.warning(loadError.value);
  } finally {
    loading.value = false;
  }
});

function setLocalAuthenticationEnabled(enabled: boolean) {
  localAuthentication.enabled = enabled;
  if (enabled) localAuthentication.clearPassword = false;
}

async function save(event: Event) {
  if (
    saving.value ||
    loading.value ||
    !backendReady.value ||
    !(event.target as HTMLFormElement).reportValidity()
  )
    return;
  saving.value = true;
  try {
    await putPorts({
      socks5: parseInt(ports.socks5),
      http: parseInt(ports.http),
      socks5WithPac: parseInt(ports.socks5WithPac),
      httpWithPac: parseInt(ports.httpWithPac),
      api: { port: parseInt(ports.api), services: services.value },
      ...(inboundOptionsSupported.value
        ? {
            localAuthentication: {
              enabled: localAuthentication.enabled,
              username: localAuthentication.username,
              password: localAuthentication.password,
              clearPassword: localAuthentication.clearPassword,
            },
            allowLocalHostAccess: allowLocalHostAccess.value,
          }
        : {}),
    });
    emit("close", true);
  } catch (err) {
    notify.warning(
      t("customAddressPort.saveFailed", { message: errorText(err) }),
    );
  } finally {
    saving.value = false;
  }
}
</script>

<template>
  <v-card tag="form" rounded="xl" @submit.prevent="save">
    <v-card-item class="px-6 pt-6 pb-2">
      <v-card-title class="md3-headline-small pa-0 d-flex align-center ga-1">
        {{ t("customAddressPort.title") }}
        <DocsLink section="inbounds" new-tab />
      </v-card-title>
    </v-card-item>
    <v-card-text class="px-6">
      <v-skeleton-loader v-if="loading" type="list-item-two-line@3" />
      <v-alert
        v-else-if="loadError"
        type="warning"
        variant="tonal"
        class="mb-4"
      >
        {{ loadError }}
      </v-alert>
      <v-expand-transition>
        <v-sheet v-if="backendReady" color="transparent">
          <v-row dense>
            <v-col v-for="field in fields" :key="field.key" cols="12" sm="6">
              <v-text-field
                v-model="ports[field.key]"
                :name="field.key"
                :label="t(field.label)"
                :placeholder="field.placeholder"
                type="number"
                min="0"
                required
                :disabled="saving"
                dir="ltr"
              />
            </v-col>
            <v-col cols="12">
              <v-select
                v-model="services"
                :items="supportedServices"
                :label="t('customAddressPort.apiServices')"
                multiple
                chips
                closable-chips
                :disabled="saving"
                dir="ltr"
              />
            </v-col>
            <v-col v-if="inboundOptionsSupported" cols="12">
              <v-switch
                :model-value="allowLocalHostAccess"
                :label="t('customAddressPort.allowLocalHostAccess')"
                color="primary"
                hide-details
                :disabled="saving"
                @update:model-value="allowLocalHostAccess = Boolean($event)"
              />
              <div class="text-medium-emphasis md3-body-small ms-4">
                {{ t("customAddressPort.allowLocalHostAccessHelp") }}
              </div>
            </v-col>
            <v-col v-if="inboundOptionsSupported" cols="12">
              <v-switch
                :model-value="localAuthentication.enabled"
                :label="t('customAddressPort.localAuthentication')"
                color="primary"
                hide-details
                :disabled="saving"
                @update:model-value="
                  setLocalAuthenticationEnabled(Boolean($event))
                "
              />
              <div class="text-medium-emphasis md3-body-small ms-4">
                {{ t("customAddressPort.localAuthenticationHelp") }}
              </div>
            </v-col>
            <template
              v-if="inboundOptionsSupported && localAuthentication.enabled"
            >
              <v-col cols="12" sm="6">
                <v-text-field
                  v-model="localAuthentication.username"
                  name="localAuthUsername"
                  :label="t('customAddressPort.authUsername')"
                  autocomplete="username"
                  :required="localAuthentication.enabled"
                  :disabled="saving"
                  dir="ltr"
                />
              </v-col>
              <v-col cols="12" sm="6">
                <v-text-field
                  v-model="localAuthentication.password"
                  name="localAuthPassword"
                  :label="t('customAddressPort.authPassword')"
                  :placeholder="
                    localAuthentication.passwordConfigured
                      ? t('customAddressPort.passwordKeepPlaceholder')
                      : ''
                  "
                  type="password"
                  autocomplete="new-password"
                  :required="!localAuthentication.passwordConfigured"
                  :disabled="saving"
                  dir="ltr"
                  @update:model-value="
                    localAuthentication.clearPassword = false
                  "
                />
              </v-col>
            </template>
            <v-col
              v-if="
                inboundOptionsSupported &&
                localAuthentication.passwordConfigured &&
                !localAuthentication.enabled
              "
              cols="12"
            >
              <v-checkbox
                v-model="localAuthentication.clearPassword"
                :label="t('customAddressPort.clearSavedCredentials')"
                color="primary"
                hide-details
                :disabled="saving"
              />
            </v-col>
          </v-row>
          <v-alert
            v-for="message in messages"
            :key="message"
            type="info"
            variant="tonal"
            density="compact"
            class="md3-body-small mb-2"
          >
            {{ message }}
          </v-alert>
        </v-sheet>
      </v-expand-transition>
    </v-card-text>
    <v-card-actions class="px-6 pb-4 flex-wrap ga-2">
      <v-spacer />
      <v-btn variant="text" :disabled="saving" @click="emit('close')">
        {{ t("operations.cancel") }}
      </v-btn>
      <v-btn
        type="submit"
        color="primary"
        variant="flat"
        :loading="saving"
        :disabled="loading || !backendReady"
      >
        {{ t("operations.confirm") }}
      </v-btn>
    </v-card-actions>
  </v-card>
</template>
