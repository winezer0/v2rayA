<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { useI18n } from "vue-i18n";
import {
  mdiDeleteOutline,
  mdiLockOutline,
  mdiPencilOutline,
  mdiShareVariant,
} from "@mdi/js";
import { deleteCustomInbound, getCustomInbound } from "@/api";
import type { CustomInbound, InboundShareTarget } from "@/api/types";
import { errorText } from "@/api/errors";
import { useConfirm, useDialog, useNotify } from "@/composables";
import DocsLink from "@/components/DocsLink.vue";
import CustomInboundShareDialog from "@/dialogs/settings/CustomInboundShare.vue";
import SettingRow from "./SettingRow.vue";

defineOptions({ name: "CustomInboundConfigCard" });
const { t } = useI18n();
const confirm = useConfirm();
const { open } = useDialog();
const notify = useNotify();
const inbounds = ref<CustomInbound[]>([]);
const loading = ref(true);
const openingForm = ref(false);
const deleting = ref<string | null>(null);
const busy = computed(
  () => loading.value || openingForm.value || deleting.value !== null,
);

onMounted(() => void loadInbounds());

async function loadInbounds() {
  loading.value = true;
  try {
    const result = await getCustomInbound();
    inbounds.value = result.inbounds ?? [];
  } catch (err) {
    notify.warning(errorText(err));
  } finally {
    loading.value = false;
  }
}

async function addInbound() {
  await openForm();
}

async function editInbound(inbound: CustomInbound) {
  await openForm(inbound);
}

async function openForm(inbound?: CustomInbound) {
  if (openingForm.value) return;
  openingForm.value = true;
  try {
    const { default: CustomInboundDialog } =
      await import("@/dialogs/settings/CustomInbound.vue");
    const handle = open<boolean>(
      CustomInboundDialog,
      { inbound },
      { width: 640 },
    );
    if (await handle.result) await loadInbounds();
  } catch (err) {
    notify.warning(errorText(err));
  } finally {
    openingForm.value = false;
  }
}

function share(item: CustomInbound) {
  const target: InboundShareTarget = {
    kind: "custom",
    tag: item.tag,
    name: item.tag,
    protocol: item.protocol,
    port: item.port,
    allowLANConn: Boolean(item.allowLANConn),
    credentialsIncluded: true,
  };
  open(CustomInboundShareDialog, { target }, { width: 480 });
}

async function remove(tag: string) {
  if (busy.value) return;
  deleting.value = tag;
  try {
    if (
      !(await confirm({
        message: t("customInbound.deleteConfirm", { tag }),
        confirmText: t("operations.delete"),
        cancelText: t("operations.cancel"),
        destructive: true,
      }))
    )
      return;
    const result = (await deleteCustomInbound({ tag })) as {
      inbounds?: CustomInbound[];
    };
    inbounds.value = result.inbounds ?? [];
  } catch (err) {
    notify.warning(
      t("customInbound.deleteFailed", { message: errorText(err) }),
    );
  } finally {
    deleting.value = null;
  }
}
</script>

<template>
  <v-list bg-color="surface-container-low" rounded="xl">
    <v-list-subheader class="d-flex align-center">
      {{ t("customInbound.configurationTitle") }}
      <DocsLink section="inbounds" />
    </v-list-subheader>
    <SettingRow
      :title="t('customInbound.title')"
      :hint="t('customInbound.hint')"
      action
      @click="addInbound"
    />
    <v-skeleton-loader v-if="loading" type="list-item-two-line@2" />
    <v-list-item
      v-else-if="!inbounds.length"
      :title="t('customInbound.empty')"
      disabled
    />
    <v-list-item
      v-for="item in inbounds"
      v-else
      :key="item.tag"
      :title="item.tag"
      lines="two"
    >
      <template #subtitle>
        <span class="d-inline-flex flex-wrap align-center ga-2" dir="ltr">
          <v-chip size="small" variant="tonal">
            {{
              item.protocol === "vmess" ? "VMess" : item.protocol.toUpperCase()
            }}
          </v-chip>
          <span class="md3-body-medium">{{ item.port }}</span>
          <v-chip
            v-if="item.protocol === 'shadowsocks' && item.method"
            size="small"
            variant="text"
            >{{ item.method }}</v-chip
          >
          <v-chip
            v-if="item.protocol === 'shadowsocks'"
            size="small"
            variant="text"
          >
            {{ item.udp ? "TCP + UDP" : "TCP" }}
          </v-chip>
          <v-chip
            v-if="
              item.allowLANConn &&
              (item.protocol === 'socks' || item.protocol === 'http') &&
              (!item.username.trim() || !item.password.trim())
            "
            size="small"
            color="warning"
            variant="tonal"
          >
            {{ t("customInbound.lanAuthRequired") }}
          </v-chip>
          <v-chip v-else-if="item.allowLANConn" size="small" variant="tonal">
            {{ t("customInbound.allowLAN") }}
          </v-chip>
          <v-chip v-if="item.allowLocalHostAccess" size="small" variant="tonal">
            {{ t("customInbound.allowLocalHostAccess") }}
          </v-chip>
          <v-icon
            v-if="item.protocol !== 'shadowsocks' && item.username"
            :icon="mdiLockOutline"
            size="18"
            :aria-label="t('customInbound.authEnabled')"
            role="img"
          />
          <v-chip v-if="item.outbound" size="small" variant="tonal">
            {{ item.outbound }}
          </v-chip>
          <v-chip
            v-if="item.outboundType === 'routingA'"
            size="small"
            variant="text"
          >
            RoutingA
          </v-chip>
        </span>
      </template>
      <template #append>
        <v-btn
          :icon="mdiShareVariant"
          variant="text"
          size="40"
          :aria-label="`${t('customInbound.share')}: ${item.tag}`"
          :disabled="busy"
          @click="share(item)"
        >
          <v-icon :icon="mdiShareVariant" size="20" />
          <v-tooltip activator="parent">{{
            t("customInbound.share")
          }}</v-tooltip>
        </v-btn>
        <v-btn
          :icon="mdiPencilOutline"
          variant="text"
          size="40"
          :aria-label="`${t('customInbound.edit')}: ${item.tag}`"
          :disabled="busy"
          @click="editInbound(item)"
        >
          <v-icon :icon="mdiPencilOutline" size="20" />
          <v-tooltip activator="parent">{{
            t("customInbound.edit")
          }}</v-tooltip>
        </v-btn>
        <v-btn
          :icon="mdiDeleteOutline"
          variant="text"
          size="40"
          :aria-label="`${t('operations.delete')}: ${item.tag}`"
          :disabled="busy"
          :loading="deleting === item.tag"
          @click="remove(item.tag)"
        >
          <v-icon :icon="mdiDeleteOutline" size="20" />
          <v-tooltip activator="parent">{{ t("operations.delete") }}</v-tooltip>
        </v-btn>
      </template>
    </v-list-item>
  </v-list>
</template>
