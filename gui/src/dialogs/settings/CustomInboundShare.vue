<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { useI18n } from "vue-i18n";
import type { InboundShareTarget } from "@/api/types";
import {
  getCustomInboundPublicIP,
  getCustomInboundShareAddresses,
  postCustomInboundShare,
  postLocalInboundShare,
} from "@/api";
import { errorText } from "@/api/errors";
import SharingDialog from "@/dialogs/Sharing.vue";
import { useDialog, useNotify } from "@/composables";
import { normalizeShareAddress } from "@/lib/share";

defineOptions({ name: "CustomInboundShareDialog" });
const props = defineProps<{ target: InboundShareTarget }>();
const emit = defineEmits<{ close: [] }>();
const { t } = useI18n();
const { open } = useDialog();
const notify = useNotify();
const address = ref("");
const addressRevision = ref(0);
const addressOptions = ref<{ interfaceName: string; ip: string }[]>([]);
const remarks = ref(props.target.name);
const errorKey = ref("");
const saving = ref(false);
const fetchingPublicIP = ref(false);
const titleKey = computed(() => {
  switch (props.target.protocol) {
    case "socks":
      return "customInbound.shareSocksTitle";
    case "http":
      return "customInbound.shareHttpTitle";
    case "shadowsocks":
      return "customInbound.shareTitle";
    case "vmess":
      return "customInbound.shareVMessTitle";
    default:
      return "customInbound.shareTitle";
  }
});

onMounted(() => void loadAddressOptions());

async function loadAddressOptions() {
  try {
    const { addresses } = await getCustomInboundShareAddresses();
    addressOptions.value = addresses ?? [];
  } catch (error) {
    notify.warning(
      t("customInbound.shareAddressListFailed", {
        message: errorText(error),
      }),
    );
  }
}

function setAddress(value: string) {
  address.value = value;
  addressRevision.value++;
  errorKey.value = "";
}

function onAddressInput() {
  addressRevision.value++;
  errorKey.value = "";
}

async function fetchPublicIP() {
  if (fetchingPublicIP.value || saving.value) return;
  fetchingPublicIP.value = true;
  const revision = addressRevision.value;
  try {
    const { ip } = await getCustomInboundPublicIP();
    if (addressRevision.value === revision) setAddress(ip);
  } catch (error) {
    notify.warning(
      t("customInbound.publicIPLookupFailed", {
        message: errorText(error),
      }),
    );
  } finally {
    fetchingPublicIP.value = false;
  }
}

async function generate(event: Event) {
  if (!(event.target as HTMLFormElement).reportValidity()) return;
  if (saving.value) return;
  saving.value = true;
  try {
    const normalizedAddress = normalizeShareAddress(address.value);
    const request = {
      address: normalizedAddress,
      remarks: remarks.value,
    };
    const { link } =
      props.target.kind === "custom"
        ? await postCustomInboundShare({ ...request, tag: props.target.tag })
        : await postLocalInboundShare({
            ...request,
            target: props.target.target,
          });
    open(
      SharingDialog,
      {
        title: t(titleKey.value),
        link,
        name: `${props.target.name} · ${normalizedAddress}:${props.target.port}`,
        type: "server",
      },
      { width: 480 },
    );
    emit("close");
  } catch (error) {
    if (error instanceof Error && error.message === "address") {
      errorKey.value = "shareAddressInvalid";
    } else {
      notify.warning(
        t("customInbound.shareFailed", { message: errorText(error) }),
      );
    }
  } finally {
    saving.value = false;
  }
}
</script>

<template>
  <v-card tag="form" rounded="xl" novalidate @submit.prevent="generate">
    <v-card-item class="px-6 pt-6 pb-2">
      <v-card-title class="md3-headline-small pa-0">
        {{ t(titleKey) }}
      </v-card-title>
      <v-card-subtitle class="pa-0 text-wrap" dir="auto">
        {{ props.target.name }} · {{ props.target.port }}
      </v-card-subtitle>
    </v-card-item>
    <v-card-text class="px-6">
      <v-alert
        :type="props.target.allowLANConn ? 'info' : 'warning'"
        variant="tonal"
        class="mb-4"
      >
        {{
          t(
            props.target.allowLANConn
              ? "customInbound.shareListenerLAN"
              : "customInbound.shareLoopbackOnly",
          )
        }}
      </v-alert>
      <v-text-field
        v-model="address"
        name="address"
        :label="t('customInbound.shareAddress')"
        :placeholder="t('customInbound.shareAddressPlaceholder')"
        :hint="t('customInbound.shareAddressHint')"
        persistent-hint
        autocomplete="off"
        spellcheck="false"
        dir="ltr"
        required
        :error-messages="
          errorKey === 'shareAddressInvalid'
            ? [t('customInbound.shareAddressInvalid')]
            : []
        "
        @update:model-value="onAddressInput"
      />
      <div
        class="share-address-options d-flex flex-wrap align-center ga-2 mb-4"
      >
        <v-btn
          type="button"
          variant="tonal"
          :loading="fetchingPublicIP"
          :disabled="saving"
          @click="fetchPublicIP"
        >
          {{ t("customInbound.fetchPublicIP") }}
        </v-btn>
        <v-btn
          v-for="option in addressOptions"
          :key="`${option.interfaceName}-${option.ip}`"
          type="button"
          variant="tonal"
          class="share-address-option"
          :disabled="saving"
          @click="setAddress(option.ip)"
        >
          <span dir="ltr">{{ option.interfaceName }} · {{ option.ip }}</span>
        </v-btn>
      </div>
      <v-text-field
        v-model="remarks"
        name="remarks"
        :label="t('customInbound.shareRemarks')"
        autocomplete="off"
        maxlength="200"
        dir="auto"
      />
      <v-alert
        :type="props.target.credentialsIncluded ? 'info' : 'warning'"
        variant="tonal"
        density="compact"
      >
        {{
          t(
            props.target.credentialsIncluded
              ? "customInbound.shareCredentialsWarning"
              : "customInbound.shareUnauthenticatedWarning",
          )
        }}
      </v-alert>
    </v-card-text>
    <v-card-actions class="px-6 pb-4">
      <v-spacer />
      <v-btn variant="text" :disabled="saving" @click="emit('close')">
        {{ t("operations.cancel") }}
      </v-btn>
      <v-btn type="submit" color="primary" variant="flat" :loading="saving">
        {{ t("customInbound.shareGenerate") }}
      </v-btn>
    </v-card-actions>
  </v-card>
</template>

<style scoped>
.share-address-option {
  max-width: 100%;
  text-transform: none;
}

.share-address-option :deep(.v-btn__content) {
  overflow-wrap: anywhere;
  white-space: normal;
}
</style>
