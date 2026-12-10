<script setup lang="ts">
import { ref } from "vue";
import { useI18n } from "vue-i18n";
import type { CustomInbound } from "@/api/types";
import SharingDialog from "@/dialogs/Sharing.vue";
import { useDialog } from "@/composables";
import { buildShadowsocksShareLink } from "@/lib/shadowsocks";

defineOptions({ name: "CustomInboundShareDialog" });
const props = defineProps<{ inbound: CustomInbound }>();
const emit = defineEmits<{ close: [] }>();
const { t } = useI18n();
const { open } = useDialog();
const address = ref("");
const remarks = ref(props.inbound.tag);
const errorKey = ref("");

function generate(event: Event) {
  if (!(event.target as HTMLFormElement).reportValidity()) return;
  try {
    const link = buildShadowsocksShareLink({
      method: props.inbound.method ?? "",
      password: props.inbound.password,
      address: address.value,
      port: props.inbound.port,
      remarks: remarks.value,
    });
    open(
      SharingDialog,
      {
        title: t("customInbound.shareTitle"),
        link,
        name: `${props.inbound.tag} · ${address.value.trim()}:${props.inbound.port}`,
        type: "server",
      },
      { width: 480 },
    );
    emit("close");
  } catch (error) {
    errorKey.value = error instanceof Error && error.message === "address"
      ? "shareAddressInvalid"
      : "sharePasswordInvalid";
  }
}
</script>

<template>
  <v-card tag="form" rounded="xl" novalidate @submit.prevent="generate">
    <v-card-item class="px-6 pt-6 pb-2">
      <v-card-title class="md3-headline-small pa-0">
        {{ t("customInbound.shareTitle") }}
      </v-card-title>
      <v-card-subtitle class="pa-0 text-wrap" dir="auto">
        {{ props.inbound.tag }} · {{ props.inbound.port }}
      </v-card-subtitle>
    </v-card-item>
    <v-card-text class="px-6">
      <v-alert
        :type="props.inbound.allowLANConn ? 'info' : 'warning'"
        variant="tonal"
        class="mb-4"
      >
        {{ t(props.inbound.allowLANConn ? "customInbound.shareListenerLAN" : "customInbound.shareLoopbackOnly") }}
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
        :error-messages="errorKey === 'shareAddressInvalid' ? [t('customInbound.shareAddressInvalid')] : []"
        @update:model-value="errorKey = ''"
      />
      <v-text-field
        v-model="remarks"
        name="remarks"
        :label="t('customInbound.shareRemarks')"
        autocomplete="off"
        maxlength="200"
        dir="auto"
      />
      <v-alert
        v-if="errorKey === 'sharePasswordInvalid'"
        type="error"
        variant="tonal"
        role="alert"
      >
        {{ t("customInbound.sharePasswordInvalid") }}
      </v-alert>
      <v-alert type="info" variant="tonal" density="compact">
        {{ t("customInbound.sharePasswordWarning") }}
      </v-alert>
    </v-card-text>
    <v-card-actions class="px-6 pb-4">
      <v-spacer />
      <v-btn variant="text" @click="emit('close')">
        {{ t("operations.cancel") }}
      </v-btn>
      <v-btn type="submit" color="primary" variant="flat">
        {{ t("customInbound.shareGenerate") }}
      </v-btn>
    </v-card-actions>
  </v-card>
</template>
