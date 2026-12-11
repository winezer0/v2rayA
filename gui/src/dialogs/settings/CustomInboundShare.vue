<script setup lang="ts">
import { ref } from "vue";
import { useI18n } from "vue-i18n";
import type { CustomInbound } from "@/api/types";
import { postCustomInboundShare } from "@/api";
import { errorText } from "@/api/errors";
import SharingDialog from "@/dialogs/Sharing.vue";
import { useDialog, useNotify } from "@/composables";
import { normalizeShareAddress } from "@/lib/share";

defineOptions({ name: "CustomInboundShareDialog" });
const props = defineProps<{ inbound: CustomInbound }>();
const emit = defineEmits<{ close: [] }>();
const { t } = useI18n();
const { open } = useDialog();
const notify = useNotify();
const address = ref("");
const remarks = ref(props.inbound.tag);
const errorKey = ref("");
const saving = ref(false);
const isShadowsocks = props.inbound.protocol === "shadowsocks";

async function generate(event: Event) {
  if (!(event.target as HTMLFormElement).reportValidity()) return;
  if (saving.value) return;
  saving.value = true;
  try {
    const normalizedAddress = normalizeShareAddress(address.value);
    const { link } = await postCustomInboundShare({
      tag: props.inbound.tag,
      address: normalizedAddress,
      remarks: remarks.value,
    });
    open(
      SharingDialog,
      {
        title: t(
          isShadowsocks
            ? "customInbound.shareTitle"
            : "customInbound.shareVMessTitle",
        ),
        link,
        name: `${props.inbound.tag} · ${normalizedAddress}:${props.inbound.port}`,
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
        {{
          t(
            isShadowsocks
              ? "customInbound.shareTitle"
              : "customInbound.shareVMessTitle",
          )
        }}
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
        {{
          t(
            props.inbound.allowLANConn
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
        v-if="isShadowsocks"
        type="info"
        variant="tonal"
        density="compact"
      >
        {{ t("customInbound.sharePasswordWarning") }}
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
