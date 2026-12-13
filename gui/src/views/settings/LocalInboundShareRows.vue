<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { useI18n } from "vue-i18n";
import { mdiShareVariant } from "@mdi/js";
import { getPorts } from "@/api";
import type {
  InboundShareTarget,
  LocalInboundShareTarget,
  Ports,
} from "@/api/types";
import { errorText } from "@/api/errors";
import { useDialog, useNotify } from "@/composables";
import CustomInboundShareDialog from "@/dialogs/settings/CustomInboundShare.vue";

defineOptions({ name: "LocalInboundShareRows" });
const { t } = useI18n();
const { open } = useDialog();
const notify = useNotify();
const ports = ref<Ports | null>(null);
const loading = ref(true);

const entries = computed(() => {
  if (!ports.value) return [];
  const configured: {
    target: LocalInboundShareTarget;
    nameKey: string;
    protocol: "socks" | "http";
    port: number;
  }[] = [
    {
      target: "socks5",
      nameKey: "customInbound.localSocks",
      protocol: "socks",
      port: ports.value.socks5,
    },
    {
      target: "http",
      nameKey: "customInbound.localHttp",
      protocol: "http",
      port: ports.value.http,
    },
    {
      target: "socks5WithPac",
      nameKey: "customInbound.localSocksWithRules",
      protocol: "socks",
      port: ports.value.socks5WithPac,
    },
    {
      target: "httpWithPac",
      nameKey: "customInbound.localHttpWithRules",
      protocol: "http",
      port: ports.value.httpWithPac,
    },
  ];
  return configured.filter((entry) => entry.port > 0);
});

onMounted(() => void refresh());

async function refresh() {
  loading.value = true;
  try {
    ports.value = await getPorts();
  } catch (error) {
    notify.warning(errorText(error));
  } finally {
    loading.value = false;
  }
}

function share(entry: (typeof entries.value)[number]) {
  if (!ports.value) return;
  const target: InboundShareTarget = {
    kind: "local",
    target: entry.target,
    name: t(entry.nameKey),
    protocol: entry.protocol,
    port: entry.port,
    allowLANConn: Boolean(ports.value.allowLANConn),
    credentialsIncluded: Boolean(ports.value.localAuthentication?.enabled),
  };
  open(CustomInboundShareDialog, { target }, { width: 480 });
}

defineExpose({ refresh });
</script>

<template>
  <v-skeleton-loader v-if="loading" type="list-item-two-line@2" />
  <v-list-item
    v-for="entry in entries"
    v-else
    :key="entry.target"
    :title="t(entry.nameKey)"
    :subtitle="String(entry.port)"
    lines="two"
  >
    <template #append>
      <v-chip
        size="small"
        :color="ports?.localAuthentication?.enabled ? 'primary' : 'warning'"
        variant="tonal"
        class="me-1"
      >
        {{
          t(
            ports?.localAuthentication?.enabled
              ? "customInbound.shareAuthEnabled"
              : "customInbound.shareNoAuth",
          )
        }}
      </v-chip>
      <v-btn
        :icon="mdiShareVariant"
        variant="text"
        size="40"
        :aria-label="`${t('customInbound.share')}: ${t(entry.nameKey)}`"
        @click="share(entry)"
      >
        <v-icon :icon="mdiShareVariant" size="20" />
        <v-tooltip activator="parent">{{ t("customInbound.share") }}</v-tooltip>
      </v-btn>
    </template>
  </v-list-item>
</template>
