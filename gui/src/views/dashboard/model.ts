import { computed, onMounted, onScopeDispose, ref, shallowRef } from "vue";
import { useI18n } from "vue-i18n";
import {
  deleteV2ray,
  getNodeLatency,
  getTouch,
  postV2ray,
  putOutboundConnections,
  putOutboundSelection,
} from "@/api";
import { watchConnected } from "@/api/connect";
import { errorText } from "@/api/errors";
import type { Touch, TouchResponse, TouchServer, Which } from "@/api/types";
import { openLoading, useDialog, useNotify } from "@/composables";
import { useAppStore } from "@/stores/app";
import { locate, runningOf, sameWhich } from "@/views/nodes/model";

export interface DashboardMember {
  key: string;
  which: Which;
  row: TouchServer;
  alive: boolean;
  latency: string;
  /** the observatory's delay */
  delay?: number;
  /** the number behind `latency`: the observatory's delay, else a measured ping; undefined when untested or timed out */
  ms?: number;
}

/** parseMs reads "157ms" / "157 ms"; anything else (TIMEOUT, empty) is undefined. */
function parseMs(text: string): number | undefined {
  const match = /^(\d+)\s*ms$/i.exec(text.trim());
  return match ? Number(match[1]) : undefined;
}

// The backend formats both quota values in GiB.
export function useDashboard() {
  const probes = new AbortController();
  onScopeDispose(() => probes.abort());
  const store = useAppStore();
  const { t } = useI18n();
  const notify = useNotify();
  const touch = shallowRef<Touch>();
  const loading = ref(true);
  const busy = ref(false);
  const error = ref("");
  const selecting = ref(false);
  const testing = ref<string>();
  const measured = ref(new Map<string, string>());
  const members = computed<DashboardMember[]>(() =>
    store.connectedServer
      .filter((which) => (which.outbound ?? "proxy") === store.outboundName)
      .flatMap((which) => {
        const row = touch.value && locate(touch.value, which);
        if (!row) return [];
        const status = store.observatory[store.outboundName]?.find((entry) =>
          sameWhich(entry.which, which),
        );
        const delay =
          status && Number.isFinite(status.delay) && status.delay >= 0
            ? status.delay
            : undefined;
        const key = JSON.stringify([
          store.outboundName,
          which._type,
          which.sub,
          which.id,
          row.address,
          row.name,
        ]);
        return [
          {
            key,
            which,
            row,
            delay,
            alive: status?.alive ?? false,
            latency:
              measured.value.get(key) ??
              (delay !== undefined ? `${delay} ms` : row.pingLatency || "—"),
            ms:
              delay ??
              parseMs(measured.value.get(key) ?? row.pingLatency ?? ""),
          },
        ];
      }),
  );
  const nodeInUse = computed(() => {
    const pinned = members.value.find((member) => member.which.selected);
    if (pinned) return pinned;
    let best: DashboardMember | undefined;
    for (const member of members.value) {
      if (
        member.alive &&
        member.delay !== undefined &&
        (best?.delay === undefined || member.delay < best.delay)
      )
        best = member;
    }
    return best ?? (members.value.length === 1 ? members.value[0] : undefined);
  });
  const stateLabel = computed(() =>
    t(
      {
        running: "common.isRunning",
        stopped: "common.notRunning",
        paused: "common.waitingNetwork",
        checking: "common.checkRunning",
      }[store.running],
    ),
  );
  const canToggle = computed(
    () => !loading.value && !busy.value && store.running !== "checking",
  );
  function apply(response: TouchResponse) {
    touch.value = response.touch;
    store.connectedServer = response.touch.connectedServer ?? [];
    store.setRunning(
      runningOf(response.running, response.networkPaused),
      response.networkPaused,
    );
  }

  // a load failure shows as the page's alert; a toast on top would say it twice
  function report(err: unknown) {
    error.value = errorText(err);
  }

  const { open: openDialog } = useDialog();
  /** editGroup lets the user pick the group's members from every node; Save replaces the list. */
  async function editGroup() {
    if (!touch.value) return;
    const outbound = store.outboundName;
    const { default: GroupMembersDialog } = await import("./GroupMembers.vue");
    const touches = await openDialog<Which[]>(
      GroupMembersDialog,
      {
        outbound,
        touch: touch.value,
        members: store.connectedServer.filter(
          (w) => (w.outbound ?? "proxy") === outbound,
        ),
      },
      { width: 560 },
    ).result;
    if (!touches) return;
    const overlay = openLoading();
    try {
      apply(await putOutboundConnections({ outbound, touches }));
      measured.value.clear();
      void testMembers();
    } catch (err) {
      notify.warning(errorText(err));
    } finally {
      overlay.close();
    }
  }
  /** sync reloads the touch; the shell calls it when the socket reopens. */
  async function sync() {
    await getTouch().then(apply).catch(report);
  }

  onMounted(async () => {
    await sync();
    loading.value = false;
    // the members' latency once on arrival, so the tile reads at a glance
    void testMembers();
  });

  async function selectNode(
    which: Which | null,
    outbound = store.outboundName,
  ) {
    if (selecting.value) return false;
    selecting.value = true;
    try {
      apply(await putOutboundSelection({ outbound, which }));
      return true;
    } catch (err) {
      notify.warning(errorText(err));
      return false;
    } finally {
      selecting.value = false;
    }
  }

  async function testNode() {
    const member = nodeInUse.value;
    if (!member || testing.value) return;
    testing.value = member.key;
    try {
      const result = await getNodeLatency([member.which], probes.signal);
      const latency = result.whiches[0]?.pingLatency;
      if (latency) measured.value.set(member.key, latency);
    } catch (err) {
      if (!probes.signal.aborted) notify.warning(errorText(err));
    } finally {
      testing.value = undefined;
    }
  }

  /** testMembers pings every member of the group; the latency tile ranks the results. */
  async function testMembers() {
    if (!members.value.length || testing.value) return;
    testing.value = "all";
    try {
      const result = await getNodeLatency(
        members.value.map((m) => m.which),
        probes.signal,
      );
      for (const which of result.whiches) {
        const member = members.value.find((m) => sameWhich(m.which, which));
        if (member && which.pingLatency)
          measured.value.set(member.key, which.pingLatency);
      }
    } catch (err) {
      if (!probes.signal.aborted) notify.warning(errorText(err));
    } finally {
      testing.value = undefined;
    }
  }

  async function toggleRunning() {
    if (!canToggle.value) return;
    const starting = store.running !== "running";
    busy.value = true;
    const overlay = openLoading();
    try {
      if (starting) {
        const control = new AbortController();
        const response = await watchConnected(
          postV2ray({ signal: control.signal }),
          () => control.abort(),
          {
            onCheckFailed: (err) =>
              notify.warning(
                t("connection.checkFailed", { message: errorText(err) }),
              ),
          },
        );
        // The watcher can finish before POST answers; fetch the confirmed state.
        apply(response ?? (await getTouch()));
      } else {
        apply(await deleteV2ray());
      }
    } catch (err) {
      notify.warning(
        t(starting ? "v2ray.startFailed" : "v2ray.stopFailed", {
          message: errorText(err),
        }),
      );
    } finally {
      overlay.close();
      busy.value = false;
    }
  }

  return {
    store,
    loading,
    busy,
    error,
    members,
    nodeInUse,
    stateLabel,
    canToggle,
    editGroup,
    selecting,
    testing,
    toggleRunning,
    sync,
    selectNode,
    testNode,
    testMembers,
  };
}
