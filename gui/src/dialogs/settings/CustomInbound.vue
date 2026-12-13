<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { useI18n } from "vue-i18n";
import { mdiAutorenew, mdiEye, mdiEyeOff, mdiHelpCircleOutline } from "@mdi/js";
import { getOutbounds, postCustomInbound, putCustomInbound } from "@/api";
import type { CustomInbound } from "@/api/types";
import { errorText } from "@/api/errors";
import { useNotify } from "@/composables";
import DocsLink from "@/components/DocsLink.vue";
import {
  generateShadowsocksPassword,
  shadowsocksInboundMethods,
  shadowsocksPasswordError,
} from "@/lib/shadowsocks";

defineOptions({ name: "CustomInboundDialog" });
const props = defineProps<{ inbound?: CustomInbound }>();
const emit = defineEmits<{ close: [saved?: boolean] }>();
const { t } = useI18n();
const notify = useNotify();
const outbounds = ref<string[]>([]);
const loading = ref(true);
const saving = ref(false);
const isEditing = computed(() => Boolean(props.inbound));
const showPassword = ref(false);
const busy = computed(() => loading.value || saving.value);
const form = ref(emptyForm());
const isShadowsocks = computed(() => form.value.protocol === "shadowsocks");
const isVMess = computed(() => form.value.protocol === "vmess");
const usesUsernamePassword = computed(
  () => form.value.protocol === "socks" || form.value.protocol === "http",
);
const ssPasswordError = computed(() =>
  isShadowsocks.value
    ? shadowsocksPasswordError(form.value.method, form.value.password)
    : "",
);
const ssPasswordErrorMessage = computed(() => {
  switch (ssPasswordError.value) {
    case "required":
      return t("customInbound.ssPasswordRequired");
    case "method":
      return t("customInbound.ssMethodInvalid");
    case "key":
      return t("customInbound.ssPasswordInvalid");
    default:
      return "";
  }
});
const protocols = computed(() => [
  { value: "socks", title: "SOCKS" },
  { value: "http", title: "HTTP" },
  { value: "shadowsocks", title: t("customInbound.shadowsocks") },
  { value: "vmess", title: "VMess" },
]);
const modes = computed(() => [
  { value: "direct", title: t("customInbound.outboundTypeDirect") },
  { value: "routingA", title: t("customInbound.outboundTypeRoutingA") },
]);
function emptyForm() {
  return {
    tag: "",
    protocol: "socks" as CustomInbound["protocol"],
    port: "",
    outbound: outbounds.value[0] ?? "",
    outboundType: "direct",
    routingARules: "",
    username: "",
    password: "",
    clientId: "",
    method: "aes-256-gcm" as (typeof shadowsocksInboundMethods)[number],
    udp: true,
    allowLANConn: false,
    allowLocalHostAccess: false,
  };
}

onMounted(async () => {
  try {
    const groups = await getOutbounds();
    outbounds.value = groups.outbounds ?? [];
    if (props.inbound) {
      form.value = {
        tag: props.inbound.tag,
        protocol: props.inbound.protocol,
        port: String(props.inbound.port),
        outbound: props.inbound.outbound,
        outboundType: props.inbound.outboundType,
        routingARules: props.inbound.routingARules,
        username: props.inbound.username,
        password: props.inbound.password,
        clientId: props.inbound.clientId ?? "",
        method: (props.inbound.method ??
          "aes-256-gcm") as (typeof shadowsocksInboundMethods)[number],
        udp: props.inbound.udp ?? true,
        allowLANConn: props.inbound.allowLANConn ?? false,
        allowLocalHostAccess: props.inbound.allowLocalHostAccess ?? false,
      };
    } else {
      form.value.outbound = outbounds.value[0] ?? "";
    }
  } catch (err) {
    notify.warning(errorText(err));
  } finally {
    loading.value = false;
  }
});

async function save(event: Event) {
  if (busy.value) return;
  if (!form.value.tag.trim() || !form.value.port) {
    notify.warning(t("customInbound.fillAll"));
    return;
  }
  if (!form.value.outbound) {
    notify.warning(t("customInbound.outboundRequired"));
    return;
  }
  if (
    usesUsernamePassword.value &&
    (!form.value.username.trim() || !form.value.password.trim())
  ) {
    const missingField = form.value.username.trim() ? "password" : "username";
    (event.target as HTMLFormElement)
      .querySelector<HTMLInputElement>(`input[name="${missingField}"]`)
      ?.focus();
    notify.warning(t("customInbound.credentialsRequired"));
    return;
  }
  if (ssPasswordError.value) {
    (event.target as HTMLFormElement)
      .querySelector<HTMLInputElement>('input[name="password"]')
      ?.focus();
    return;
  }
  if (!(event.target as HTMLFormElement).reportValidity()) return;
  saving.value = true;
  try {
    const inbound: CustomInbound = {
      tag: form.value.tag.trim(),
      protocol: form.value.protocol,
      port: Number(form.value.port),
      outbound: form.value.outbound,
      outboundType: form.value.outboundType,
      routingARules:
        form.value.outboundType === "routingA" ? form.value.routingARules : "",
      username:
        form.value.protocol === "socks" || form.value.protocol === "http"
          ? form.value.username.trim()
          : "",
      allowLANConn: form.value.allowLANConn,
      allowLocalHostAccess: form.value.allowLocalHostAccess,
      password:
        form.value.protocol === "socks" || form.value.protocol === "http"
          ? form.value.password
          : form.value.protocol === "shadowsocks"
            ? form.value.password
            : "",
      ...(form.value.protocol === "shadowsocks"
        ? {
            method: form.value.method,
            udp: form.value.udp,
          }
        : {}),
      ...(form.value.protocol === "vmess" && form.value.clientId
        ? { clientId: form.value.clientId }
        : {}),
    };
    if (isEditing.value) await putCustomInbound(inbound);
    else await postCustomInbound(inbound);
    emit("close", true);
  } catch (err) {
    notify.warning(t("customInbound.saveFailed", { message: errorText(err) }));
  } finally {
    saving.value = false;
  }
}

function generateBase64UrlCredential(byteLength: number): string {
  const bytes = globalThis.crypto.getRandomValues(new Uint8Array(byteLength));
  return globalThis
    .btoa(String.fromCharCode(...bytes))
    .replace(/\+/g, "-")
    .replace(/\//g, "_")
    .replace(/=+$/g, "");
}

function generatePassword() {
  if (usesUsernamePassword.value) {
    form.value.username = generateBase64UrlCredential(16);
    form.value.password = generateBase64UrlCredential(24);
    return;
  }
  try {
    form.value.password = generateShadowsocksPassword(form.value.method);
  } catch {
    notify.warning(t("customInbound.ssMethodInvalid"));
  }
}
</script>

<template>
  <v-card tag="form" rounded="xl" novalidate @submit.prevent="save">
    <v-card-item class="px-6 pt-6 pb-2">
      <v-card-title class="md3-headline-small pa-0 d-flex align-center ga-1">
        {{ t(isEditing ? "customInbound.editTitle" : "customInbound.addNew") }}
        <DocsLink section="inbounds" new-tab />
      </v-card-title>
    </v-card-item>
    <v-card-text class="px-6">
      <v-skeleton-loader
        v-if="loading"
        type="list-item-two-line"
        class="mb-4"
      />
      <v-row dense>
        <v-col cols="12" sm="6">
          <v-text-field
            v-model="form.tag"
            name="tag"
            :label="t('customInbound.tag')"
            :placeholder="t('customInbound.tagPlaceholder')"
            :disabled="busy || isEditing"
            required
          />
        </v-col>
        <v-col cols="12" sm="6">
          <v-select
            v-model="form.protocol"
            :items="protocols"
            :label="t('customInbound.protocol')"
            :disabled="busy || isEditing"
          />
        </v-col>
        <v-col cols="12" sm="6">
          <v-text-field
            v-model="form.port"
            name="port"
            :label="t('customInbound.port')"
            :placeholder="t('customInbound.portPlaceholder')"
            type="number"
            min="1"
            max="65535"
            :disabled="busy"
            required
            dir="ltr"
          />
        </v-col>
        <v-col cols="12" sm="6">
          <v-select
            v-model="form.outbound"
            :items="outbounds"
            :label="t('customInbound.outbound')"
            :placeholder="t('customInbound.outboundPlaceholder')"
            :disabled="busy"
          />
        </v-col>
        <v-col cols="12">
          <v-select
            v-model="form.outboundType"
            :items="modes"
            :label="t('customInbound.outboundType')"
            :disabled="busy"
          />
          <v-expand-transition>
            <v-textarea
              v-if="form.outboundType === 'routingA'"
              v-model="form.routingARules"
              name="routingARules"
              :label="t('customInbound.routingARules')"
              :placeholder="t('customInbound.routingARulesPlaceholder')"
              :disabled="busy"
              rows="6"
              dir="ltr"
            />
          </v-expand-transition>
        </v-col>
        <v-col v-if="isShadowsocks" cols="12" sm="6">
          <v-select
            v-model="form.method"
            :items="shadowsocksInboundMethods"
            :label="t('customInbound.ssMethod')"
            :disabled="busy"
          />
        </v-col>
        <v-col v-if="!isShadowsocks && !isVMess" cols="12" sm="6">
          <v-text-field
            v-model="form.username"
            name="username"
            :label="t('customInbound.username')"
            :required="usesUsernamePassword"
            :disabled="busy"
            autocomplete="off"
            dir="ltr"
          />
        </v-col>
        <v-col v-if="!isVMess" cols="12" sm="6">
          <v-text-field
            v-model="form.password"
            name="password"
            :label="
              t(
                isShadowsocks
                  ? 'customInbound.ssPassword'
                  : 'customInbound.password',
              )
            "
            :placeholder="
              isShadowsocks
                ? t('customInbound.ssPasswordPlaceholder')
                : undefined
            "
            :type="showPassword ? 'text' : 'password'"
            :append-inner-icon="showPassword ? mdiEyeOff : mdiEye"
            :disabled="busy"
            autocomplete="off"
            dir="ltr"
            :required="isShadowsocks || usesUsernamePassword"
            :hint="
              isShadowsocks ? t('customInbound.ssPasswordHint') : undefined
            "
            :persistent-hint="isShadowsocks"
            :error-messages="
              ssPasswordErrorMessage ? [ssPasswordErrorMessage] : []
            "
            @click:append-inner="showPassword = !showPassword"
          />
        </v-col>
        <v-col v-if="!isVMess" cols="12" sm="6" class="d-flex align-center">
          <v-btn
            type="button"
            :prepend-icon="mdiAutorenew"
            variant="tonal"
            size="small"
            :disabled="busy"
            @click="generatePassword"
          >
            {{ t("customInbound.generatePassword") }}
          </v-btn>
        </v-col>
        <v-col v-if="isShadowsocks" cols="12" sm="6">
          <v-checkbox
            v-model="form.udp"
            :label="t('customInbound.udp')"
            :disabled="busy"
            hide-details
          />
        </v-col>
        <v-col cols="12" sm="6">
          <v-checkbox
            v-model="form.allowLANConn"
            :label="t('customInbound.allowLAN')"
            :disabled="busy"
            hide-details
          />
        </v-col>
        <v-col cols="12" sm="6">
          <div class="d-flex align-center">
            <v-checkbox
              v-model="form.allowLocalHostAccess"
              :label="t('customInbound.allowLocalHostAccess')"
              :disabled="busy"
              class="flex-grow-1"
              hide-details
            />
            <v-tooltip
              :text="t('customInbound.allowLocalHostAccessHint')"
              max-width="360"
              open-on-click
            >
              <template #activator="{ props: tip }">
                <v-btn
                  v-bind="tip"
                  type="button"
                  :icon="mdiHelpCircleOutline"
                  variant="text"
                  size="48"
                  color="on-surface-variant"
                  :aria-label="`${t('operations.helpManual')}: ${t('customInbound.allowLocalHostAccess')}`"
                />
              </template>
            </v-tooltip>
          </div>
        </v-col>
      </v-row>
      <v-alert
        v-if="isVMess"
        type="info"
        variant="tonal"
        density="compact"
        class="mb-3 md3-body-small"
      >
        {{ t("customInbound.vmessClientHint") }}
      </v-alert>
    </v-card-text>
    <v-card-actions class="px-6 pb-4">
      <v-spacer />
      <v-btn variant="text" :disabled="saving" @click="emit('close')">
        {{ t("operations.close") }}
      </v-btn>
      <v-btn
        type="submit"
        color="primary"
        variant="flat"
        :loading="saving"
        :disabled="loading"
      >
        {{ t(isEditing ? "customInbound.saveChanges" : "operations.add") }}
      </v-btn>
    </v-card-actions>
  </v-card>
</template>
