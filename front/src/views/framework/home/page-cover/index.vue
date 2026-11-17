<template>
  <section class="dashboard">
    <header class="dashboard-header">
      <div>
        <div class="dashboard-title-row">
          <h1>{{ t("octo.home.title") }}</h1>
          <span v-if="settingStore.version" class="version">v{{ settingStore.version }}</span>
        </div>
        <p>{{ t("octo.home.subtitle") }}</p>
      </div>
      <div class="header-actions">
        <a-button @click="go('/tutorial')"><fs-icon icon="lucide:book-open-text" />{{ t("octo.home.tutorial") }}</a-button>
        <a-button @click="go('/sys/plan')"><fs-icon icon="lucide:plus" />{{ t("octo.home.newPlan") }}</a-button>
        <a-button type="primary" @click="go('/sys/repository')"><fs-icon icon="lucide:plus" />{{ t("octo.home.addRepository") }}</a-button>
      </div>
    </header>

    <a-alert v-if="errorMessage" class="dashboard-alert" type="warning" show-icon :message="t('octo.home.loadingError')" :description="errorMessage">
      <template #action
        ><a-button size="small" @click="loadDashboard">{{ t("octo.home.retry") }}</a-button></template
      >
    </a-alert>

    <section class="overview-strip" :aria-label="t('octo.home.resourceOverview')">
      <div v-for="stat in stats" :key="stat.key" class="metric">
        <div class="metric-heading">
          <span>{{ t(`octo.home.${stat.key}`) }}</span
          ><fs-icon :icon="stat.icon" />
        </div>
        <div class="metric-value">
          <a-spin v-if="loading || (stat.key === 'snapshots' && snapshotLoading)" size="small" /><strong v-else>{{ stat.value }}</strong>
        </div>
        <div class="metric-note">{{ stat.note }}</div>
      </div>
    </section>

    <div class="dashboard-grid">
      <section id="flow" class="panel flow-panel">
        <div class="panel-heading">
          <div>
            <h2>{{ t("octo.home.dataFlow") }}</h2>
            <p>{{ t("octo.home.planRoutes") }}</p>
          </div>
          <span class="panel-count">{{ t("octo.home.routeCount", { count: enabledPlans.length }) }}</span>
        </div>
        <div v-if="loading" class="panel-state"><a-spin /></div>
        <div v-else-if="flowPlans.length" class="route-list">
          <div v-for="plan in flowPlans" :key="plan.id" class="route-row">
            <div class="route-plan">
              <fs-icon icon="lucide:calendar-check" /><span>{{ plan.name }}</span>
            </div>
            <div class="route-endpoint">
              <span class="endpoint-icon"><fs-icon icon="lucide:server" /></span>
              <span class="endpoint-copy"
                ><small>{{ t("octo.home.flowSource") }}</small
                ><strong>{{ sourceName(plan.sourceId) }}</strong></span
              >
            </div>
            <fs-icon class="route-arrow" icon="lucide:arrow-right" />
            <div class="route-endpoint">
              <span class="endpoint-icon repository-icon"><fs-icon icon="lucide:database" /></span>
              <span class="endpoint-copy"
                ><small>{{ t("octo.home.flowDestination") }}</small
                ><strong>{{ repositoryName(plan.repositoryId) }}</strong></span
              >
            </div>
            <a-tag v-if="plan.enabled" color="success">{{ t("octo.home.planEnabled") }}</a-tag>
          </div>
          <a-button v-if="enabledPlans.length > flowPlans.length" class="more-routes" type="link" @click="go('/sys/plan/flow')">
            {{ t("octo.home.activeRoutes", { count: enabledPlans.length }) }}
            <fs-icon icon="lucide:arrow-right" />
          </a-button>
        </div>
        <a-empty v-else class="panel-empty" :description="t('octo.home.noRoutes')">
          <a-button type="primary" @click="go('/sys/plan')">{{ t("octo.home.newPlan") }}</a-button>
        </a-empty>
      </section>

      <section class="panel latest-panel">
        <div class="panel-heading">
          <h2>{{ t("octo.home.latestRun") }}</h2>
          <a-button type="link" @click="go('/sys/plan/runs')">{{ t("octo.home.viewRuns") }}<fs-icon icon="lucide:arrow-right" /></a-button>
        </div>
        <div v-if="loading" class="panel-state"><a-spin /></div>
        <div v-else-if="latestRun" class="latest-content">
          <div class="latest-state" :class="`tone-${statusTone(latestRun.status)}`">
            <span class="state-icon"><fs-icon :icon="statusIcon(latestRun.status)" /></span>
            <div>
              <strong>{{ statusLabel(latestRun.status) }}</strong
              ><span>{{ latestRun.planName || t("octo.home.unknownPlan") }}</span>
            </div>
          </div>
          <div class="latest-meta">
            <div>
              <span>{{ t("octo.home.runAt") }}</span
              ><strong>{{ formatTimestamp(latestRun.startedAt) }}</strong>
            </div>
            <div>
              <span>{{ t("octo.home.duration") }}</span
              ><strong>{{ runDuration(latestRun) || "—" }}</strong>
            </div>
            <div>
              <span>{{ t("octo.home.runId") }}</span
              ><strong>#{{ latestRun.id }}</strong>
            </div>
            <div>
              <span>{{ t("octo.home.targetRepository") }}</span
              ><strong>{{ repositoryName(runRepositoryId(latestRun)) }}</strong>
            </div>
          </div>
          <div v-if="latestRun.error" class="latest-error">{{ latestRun.error }}</div>
        </div>
        <a-empty v-else class="panel-empty latest-empty" :description="t('octo.home.notRun')" />
      </section>
    </div>

    <section id="activity" class="panel recent-panel">
      <div class="panel-heading recent-heading">
        <div>
          <h2>{{ t("octo.home.runRecords") }}</h2>
          <span class="record-count">{{ t("octo.home.runListCount", { count: visibleRuns.length }) }}</span>
        </div>
        <div class="run-filters" role="group" :aria-label="t('octo.home.status')">
          <button v-for="filter in filters" :key="filter.value" type="button" class="filter-button" :class="{ active: activeFilter === filter.value }" @click="activeFilter = filter.value">
            {{ t(`octo.home.${filter.label}`) }}
          </button>
        </div>
      </div>
      <div v-if="loading" class="panel-state"><a-spin /></div>
      <a-empty v-else-if="visibleRuns.length === 0 && runs.length === 0" class="table-empty" :description="t('octo.home.noRuns')" />
      <a-empty v-else-if="visibleRuns.length === 0" class="table-empty" :description="t('octo.home.noMatchingRuns')" />
      <div v-else class="table-scroll">
        <table>
          <thead>
            <tr>
              <th>{{ t("octo.home.plans") }}</th>
              <th>{{ t("octo.home.source") }}</th>
              <th>{{ t("octo.home.targetRepository") }}</th>
              <th>{{ t("octo.home.runAt") }}</th>
              <th>{{ t("octo.home.status") }}</th>
              <th>{{ t("octo.home.duration") }}</th>
              <th>{{ t("octo.home.actions") }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="run in visibleRuns" :key="run.id">
              <td>
                <div class="run-name">
                  <span class="run-mark"><fs-icon icon="lucide:folder" /></span><strong>{{ run.planName || t("octo.home.unknownPlan") }}</strong>
                </div>
              </td>
              <td>{{ sourceName(runSourceId(run)) }}</td>
              <td>{{ repositoryName(runRepositoryId(run)) }}</td>
              <td>{{ formatTimestamp(run.startedAt) }}</td>
              <td>
                <span class="status-pill" :class="`tone-${statusTone(run.status)}`">{{ statusLabel(run.status) }}</span>
              </td>
              <td>{{ runDuration(run) || "—" }}</td>
              <td>
                <a-space size="small">
                  <a-tooltip :title="t('octo.home.openRuns')"
                    ><a-button aria-label="查看运行记录" size="small" type="text" @click="go('/sys/plan/runs')"><fs-icon icon="lucide:scroll-text" /></a-button
                  ></a-tooltip>
                  <a-tooltip v-if="runRepositoryId(run)" :title="t('octo.home.openRepository')"
                    ><a-button aria-label="查看仓库快照" size="small" type="text" @click="go(`/sys/repository/${runRepositoryId(run)}`)"><fs-icon icon="lucide:database" /></a-button
                  ></a-tooltip>
                </a-space>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <div class="table-footer">
        <span>{{ t("octo.home.runListCount", { count: visibleRuns.length }) }}</span
        ><a href="#activity" @click.prevent="go('/sys/plan/runs')">{{ t("octo.home.viewRuns") }}</a>
      </div>
    </section>
  </section>
</template>

<script lang="tsx" setup>
import { computed, onMounted, ref } from "vue";
import { useRouter } from "vue-router";
import { getPluginInstancePage, getPluginInstanceSnapshots, type PluginInstance } from "/@/views/sys/plugin/plugin-api";
import { getBackupPlanPage, getBackupRunPage, type BackupPlan, type BackupTask } from "/@/views/sys/plan/api";
import { useSettingStore } from "/@/store/modules/settings";
import { useI18n } from "/@/locales";
import { formatRunDuration } from "./home-data";

interface PageResult<T> {
  records?: T[];
  total?: number;
}

interface DashboardRun extends BackupTask {
  planName?: string;
  repositoryId?: number;
}

const router = useRouter();
const settingStore = useSettingStore();
const { t, locale } = useI18n();
const loading = ref(true);
const errorMessage = ref("");
const repositories = ref<PluginInstance[]>([]);
const sources = ref<PluginInstance[]>([]);
const plans = ref<BackupPlan[]>([]);
const runs = ref<DashboardRun[]>([]);
const repositoryCount = ref(0);
const sourceCount = ref(0);
const planCount = ref(0);
const snapshotCount = ref(0);
const snapshotLoading = ref(false);
const activeFilter = ref("all");
const filters = [
  { value: "all", label: "all" },
  { value: "success", label: "success" },
  { value: "active", label: "running" },
  { value: "failed", label: "failed" }
];

const enabledPlans = computed(() => plans.value.filter((plan) => plan.enabled));
const flowPlans = computed(() => enabledPlans.value.slice(0, 3));
const latestRun = computed(() => runs.value[0]);
const visibleRuns = computed(() => {
  if (activeFilter.value === "all") {
    return runs.value;
  }
  if (activeFilter.value === "active") {
    return runs.value.filter((run) => run.status === "running" || run.status === "queued");
  }
  return runs.value.filter((run) => run.status === activeFilter.value);
});
const stats = computed(() => [
  { key: "sources", value: sourceCount.value, note: sourceCount.value ? t("octo.home.configured") : t("octo.home.notConfigured"), icon: "lucide:server" },
  { key: "repositories", value: repositoryCount.value, note: repositoryCount.value ? t("octo.home.configured") : t("octo.home.notConfigured"), icon: "lucide:database" },
  { key: "plans", value: planCount.value, note: t("octo.home.activeRoutes", { count: enabledPlans.value.length }), icon: "lucide:calendar-check" },
  { key: "snapshots", value: snapshotCount.value, note: snapshotCount.value ? t("octo.home.restorable") : t("octo.home.emptySnapshotCount"), icon: "lucide:history" }
]);

function go(path: string) {
  void router.push(path);
}

function sourceName(id?: number) {
  return sources.value.find((source) => Number(source.id) === Number(id))?.name || t("octo.home.unknownSource");
}

function repositoryName(id?: number) {
  return repositories.value.find((repository) => Number(repository.id) === Number(id))?.name || t("octo.home.unknownRepository");
}

function getPlanForRun(run: DashboardRun) {
  return plans.value.find((plan) => Number(plan.id) === Number(run.planId));
}

function runSourceId(run: DashboardRun) {
  return getPlanForRun(run)?.sourceId;
}

function runRepositoryId(run: DashboardRun) {
  return run.repositoryId || getPlanForRun(run)?.repositoryId;
}

function statusLabel(status: string) {
  if (status === "success") {
    return t("octo.home.success");
  }
  if (status === "failed") {
    return t("octo.home.failed");
  }
  if (status === "queued") {
    return t("octo.home.queued");
  }
  return t("octo.home.running");
}

function statusTone(status: string) {
  if (status === "success") {
    return "success";
  }
  if (status === "failed") {
    return "failed";
  }
  return "active";
}

function statusIcon(status: string) {
  if (status === "success") {
    return "lucide:check";
  }
  if (status === "failed") {
    return "lucide:circle-x";
  }
  return "lucide:loader-circle";
}

function formatTimestamp(timestamp?: number) {
  if (!timestamp) {
    return "—";
  }
  return new Date(timestamp).toLocaleString(locale.value, { month: "2-digit", day: "2-digit", hour: "2-digit", minute: "2-digit", hour12: false });
}

function runDuration(run: DashboardRun) {
  return formatRunDuration(run.startedAt, run.finishedAt, run.status, Date.now(), locale.value);
}

async function loadSnapshotCount(instances: PluginInstance[]) {
  snapshotLoading.value = true;
  const results = await Promise.allSettled(instances.map((repository) => getPluginInstanceSnapshots(repository.id)));
  snapshotCount.value = results.reduce((count, result) => {
    if (result.status === "fulfilled" && Array.isArray(result.value)) {
      return count + result.value.length;
    }
    return count;
  }, 0);
  const failures = results.filter((result) => result.status === "rejected").length;
  if (failures > 0) {
    errorMessage.value = `${errorMessage.value}${errorMessage.value ? "；" : ""}${t("octo.home.snapshotLoadError", { count: failures })}`;
  }
  snapshotLoading.value = false;
}

async function loadDashboard() {
  loading.value = true;
  errorMessage.value = "";
  const [repositoryResult, sourceResult, planResult, runResult] = await Promise.allSettled([
    getPluginInstancePage({ offset: 0, limit: 1000, pluginType: "repository" }),
    getPluginInstancePage({ offset: 0, limit: 1000, pluginType: "source" }),
    getBackupPlanPage({ offset: 0, limit: 1000 }),
    getBackupRunPage({ offset: 0, limit: 6 })
  ]);

  if (repositoryResult.status === "fulfilled") {
    const page = repositoryResult.value as PageResult<PluginInstance>;
    repositories.value = page.records || [];
    repositoryCount.value = Number(page.total ?? repositories.value.length);
    void loadSnapshotCount(repositories.value);
  }
  if (sourceResult.status === "fulfilled") {
    const page = sourceResult.value as PageResult<PluginInstance>;
    sources.value = page.records || [];
    sourceCount.value = Number(page.total ?? sources.value.length);
  }
  if (planResult.status === "fulfilled") {
    const page = planResult.value as PageResult<BackupPlan>;
    plans.value = page.records || [];
    planCount.value = Number(page.total ?? plans.value.length);
  }
  if (runResult.status === "fulfilled") {
    runs.value = (runResult.value as PageResult<DashboardRun>).records || [];
  }

  const errors = [repositoryResult, sourceResult, planResult, runResult].flatMap((result) => {
    if (result.status === "rejected") {
      return [result.reason instanceof Error ? result.reason.message : String(result.reason)];
    }
    return [];
  });
  if (errors.length > 0) {
    errorMessage.value = errors.join("；");
  }
  loading.value = false;
}

onMounted(loadDashboard);
</script>

<style lang="less">
.dashboard {
  --home-ink: #171717;
  --home-muted: #707070;
  --home-line: #dedede;
  --home-surface: #fff;
  --home-subtle: #f7f7f8;
  --home-accent: #e4002b;
  --home-green: #18864b;
  --home-amber: #a46400;
  --home-red: #c92a3d;
  width: 100%;
  min-height: 100%;
  padding: 30px 38px 48px;
  color: var(--home-ink);
  background: var(--home-subtle);
  box-sizing: border-box;

  .dashboard-header,
  .header-actions,
  .dashboard-title-row,
  .metric-heading,
  .panel-heading,
  .route-row,
  .route-plan,
  .route-endpoint,
  .latest-state,
  .run-name,
  .table-footer,
  .recent-heading,
  .run-filters {
    display: flex;
    align-items: center;
  }

  .dashboard-header {
    justify-content: space-between;
    gap: 22px;
    margin-bottom: 22px;
  }

  .dashboard-title-row {
    gap: 10px;
  }
  h1 {
    margin: 0;
    font-size: 27px;
    font-weight: 580;
    line-height: 1.25;
  }
  .dashboard-header p {
    margin: 6px 0 0;
    color: var(--home-muted);
    font-size: 13px;
  }
  .version {
    padding: 2px 6px;
    color: #666;
    background: #ededee;
    font-size: 11px;
  }
  .header-actions {
    justify-content: flex-end;
    gap: 8px;
    flex-wrap: wrap;
  }
  .header-actions .ant-btn {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    height: 36px;
    border-radius: 2px;
    font-size: 12px;
  }
  .header-actions .ant-btn-primary {
    background: var(--home-accent);
    border-color: var(--home-accent);
  }
  .header-actions .ant-btn-primary:hover {
    background: #c90026;
    border-color: #c90026;
  }
  .header-actions .fs-icon {
    font-size: 15px;
  }
  .dashboard-alert {
    margin-bottom: 16px;
  }

  .overview-strip {
    display: grid;
    grid-template-columns: repeat(4, minmax(0, 1fr));
    margin-bottom: 18px;
    background: var(--home-surface);
    border: 1px solid var(--home-line);
  }
  .metric {
    min-height: 104px;
    padding: 16px 20px;
    border-right: 1px solid var(--home-line);
  }
  .metric:last-child {
    border-right: 0;
  }
  .metric-heading {
    justify-content: space-between;
    color: var(--home-muted);
    font-size: 12px;
  }
  .metric-heading .fs-icon {
    color: #888;
    font-size: 16px;
  }
  .metric-value {
    display: flex;
    align-items: center;
    min-height: 37px;
    margin-top: 2px;
  }
  .metric-value strong {
    font-size: 28px;
    line-height: 1;
    font-weight: 560;
    font-variant-numeric: tabular-nums;
  }
  .metric-note {
    margin-top: 3px;
    color: var(--home-muted);
    font-size: 11px;
  }

  .dashboard-grid {
    display: grid;
    grid-template-columns: minmax(0, 1.65fr) minmax(300px, 0.8fr);
    gap: 16px;
  }
  .panel {
    min-width: 0;
    background: var(--home-surface);
    border: 1px solid var(--home-line);
  }
  .panel-heading {
    min-height: 58px;
    justify-content: space-between;
    gap: 12px;
    padding: 10px 20px;
    border-bottom: 1px solid var(--home-line);
  }
  .panel-heading h2 {
    margin: 0;
    font-size: 15px;
    font-weight: 600;
  }
  .panel-heading p {
    margin: 3px 0 0;
    color: var(--home-muted);
    font-size: 11px;
  }
  .panel-count {
    color: var(--home-muted);
    font-size: 11px;
    white-space: nowrap;
  }
  .panel-heading .ant-btn {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    height: auto;
    padding: 3px 0;
    font-size: 11px;
  }
  .panel-heading .fs-icon {
    font-size: 13px;
  }
  .flow-panel,
  .latest-panel {
    min-height: 298px;
  }
  .panel-state {
    display: grid;
    min-height: 230px;
    place-items: center;
  }
  .route-list {
    padding: 4px 20px 10px;
  }
  .route-row {
    min-height: 65px;
    gap: 12px;
    border-bottom: 1px solid #ededed;
  }
  .route-plan {
    width: 120px;
    flex: none;
    gap: 7px;
    color: #555;
    font-size: 11px;
  }
  .route-plan .fs-icon {
    flex: none;
    color: #777;
    font-size: 14px;
  }
  .route-plan span {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .route-endpoint {
    min-width: 0;
    flex: 1;
    gap: 9px;
  }
  .endpoint-icon {
    width: 30px;
    height: 30px;
    display: grid;
    flex: none;
    place-items: center;
    color: #3b3b3b;
    background: #f1f1f1;
  }
  .endpoint-icon .fs-icon {
    font-size: 16px;
  }
  .repository-icon {
    color: #5c5c5c;
    background: #ededed;
  }
  .endpoint-copy {
    min-width: 0;
  }
  .endpoint-copy small,
  .endpoint-copy strong {
    display: block;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .endpoint-copy small {
    color: var(--home-muted);
    font-size: 10px;
  }
  .endpoint-copy strong {
    margin-top: 1px;
    font-size: 11px;
    font-weight: 570;
  }
  .route-arrow {
    flex: none;
    color: var(--home-accent);
    font-size: 16px;
  }
  .route-row .ant-tag {
    margin: 0;
    padding: 0 5px;
    border-radius: 2px;
    font-size: 10px;
    line-height: 19px;
  }
  .more-routes {
    display: flex;
    align-items: center;
    gap: 4px;
    margin: 6px auto 0;
    font-size: 11px;
  }
  .panel-empty {
    padding: 34px 12px;
  }
  .latest-content {
    padding: 20px;
  }
  .latest-state {
    gap: 10px;
    padding-bottom: 16px;
    border-bottom: 1px solid var(--home-line);
  }
  .state-icon {
    width: 36px;
    height: 36px;
    display: grid;
    flex: none;
    place-items: center;
    color: var(--home-green);
    background: #eaf5ee;
  }
  .state-icon .fs-icon {
    font-size: 18px;
  }
  .tone-failed .state-icon {
    color: var(--home-red);
    background: #faecee;
  }
  .tone-active .state-icon {
    color: var(--home-amber);
    background: #faf2e6;
  }
  .latest-state strong,
  .latest-state span {
    display: block;
  }
  .latest-state strong {
    font-size: 12px;
    font-weight: 600;
  }
  .latest-state div > span {
    margin-top: 2px;
    color: var(--home-muted);
    font-size: 11px;
  }
  .latest-meta {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 14px 10px;
    padding: 16px 0 2px;
  }
  .latest-meta span,
  .latest-meta strong {
    display: block;
  }
  .latest-meta span {
    color: var(--home-muted);
    font-size: 10px;
  }
  .latest-meta strong {
    margin-top: 3px;
    overflow: hidden;
    font-size: 11px;
    font-weight: 570;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .latest-error {
    margin-top: 12px;
    padding: 8px 10px;
    color: var(--home-red);
    background: #fff4f4;
    font-size: 11px;
    overflow-wrap: anywhere;
  }
  .latest-empty {
    display: flex;
    min-height: 230px;
    flex-direction: column;
    justify-content: center;
  }

  .recent-panel {
    margin-top: 18px;
  }
  .recent-heading {
    min-height: 60px;
  }
  .recent-heading > div:first-child {
    display: flex;
    align-items: baseline;
    gap: 10px;
  }
  .record-count {
    color: var(--home-muted);
    font-size: 11px;
  }
  .run-filters {
    gap: 3px;
  }
  .filter-button {
    min-height: 28px;
    padding: 4px 10px;
    color: #666;
    background: transparent;
    border: 0;
    cursor: pointer;
    font-size: 11px;
  }
  .filter-button.active {
    color: var(--home-ink);
    background: #efeff0;
  }
  .table-scroll {
    overflow-x: auto;
  }
  table {
    width: 100%;
    border-collapse: collapse;
    text-align: left;
  }
  th {
    padding: 11px 18px;
    color: #777;
    background: #fafafa;
    font-size: 10px;
    font-weight: 500;
    white-space: nowrap;
  }
  td {
    padding: 12px 18px;
    border-top: 1px solid #ededed;
    font-size: 11px;
    white-space: nowrap;
  }
  td strong {
    font-weight: 570;
  }
  .run-name {
    gap: 8px;
  }
  .run-mark {
    width: 25px;
    height: 25px;
    display: grid;
    flex: none;
    place-items: center;
    color: #555;
    background: #f1f1f1;
  }
  .run-mark .fs-icon {
    font-size: 13px;
  }
  .status-pill {
    display: inline-flex;
    align-items: center;
    gap: 6px;
  }
  .status-pill::before {
    width: 6px;
    height: 6px;
    border-radius: 50%;
    background: var(--home-green);
    content: "";
  }
  .status-pill.tone-failed {
    color: var(--home-red);
  }
  .status-pill.tone-failed::before {
    background: var(--home-red);
  }
  .status-pill.tone-active {
    color: var(--home-amber);
  }
  .status-pill.tone-active::before {
    background: #c5861a;
  }
  .table-empty {
    padding: 28px;
  }
  .table-footer {
    justify-content: space-between;
    padding: 11px 18px;
    color: var(--home-muted);
    border-top: 1px solid var(--home-line);
    font-size: 10px;
  }
  .table-footer a {
    color: var(--home-ink);
    text-decoration: underline;
    text-underline-offset: 3px;
  }

  @media (max-width: 1050px) {
    padding: 24px;
    .dashboard-grid {
      grid-template-columns: minmax(0, 1.3fr) minmax(270px, 0.85fr);
      gap: 12px;
    }
    .route-list {
      padding-right: 14px;
      padding-left: 14px;
    }
    .route-row {
      gap: 8px;
    }
    .route-plan {
      width: 95px;
    }
    th,
    td {
      padding-right: 12px;
      padding-left: 12px;
    }
  }

  @media (max-width: 760px) {
    padding: 20px 16px 32px;
    .dashboard-header {
      align-items: flex-start;
      flex-direction: column;
      gap: 15px;
    }
    h1 {
      font-size: 24px;
    }
    .header-actions {
      justify-content: flex-start;
      width: 100%;
    }
    .header-actions .ant-btn {
      flex: 1;
      padding: 0 8px;
    }
    .overview-strip {
      grid-template-columns: 1fr 1fr;
    }
    .metric {
      min-height: 91px;
      padding: 14px;
      border-bottom: 1px solid var(--home-line);
    }
    .metric:nth-child(2) {
      border-right: 0;
    }
    .metric:nth-child(n + 3) {
      border-bottom: 0;
    }
    .metric-value strong {
      font-size: 25px;
    }
    .dashboard-grid {
      grid-template-columns: 1fr;
      gap: 12px;
    }
    .flow-panel,
    .latest-panel {
      min-height: 0;
    }
    .route-list {
      padding: 4px 12px 10px;
    }
    .route-row {
      min-height: 64px;
      gap: 7px;
    }
    .route-plan {
      width: 72px;
      font-size: 10px;
    }
    .route-plan .fs-icon {
      display: none;
    }
    .route-endpoint {
      gap: 6px;
    }
    .endpoint-icon {
      width: 25px;
      height: 25px;
    }
    .endpoint-copy strong {
      font-size: 10px;
    }
    .route-arrow {
      font-size: 13px;
    }
    .route-row .ant-tag {
      display: none;
    }
    .recent-heading {
      align-items: flex-start;
      flex-direction: column;
      gap: 8px;
      padding-top: 12px;
      padding-bottom: 10px;
    }
    .run-filters {
      width: 100%;
      justify-content: space-between;
    }
    .filter-button {
      padding-right: 8px;
      padding-left: 8px;
    }
  }

  @media (max-width: 400px) {
    .header-actions {
      gap: 5px;
    }
    .header-actions .ant-btn {
      font-size: 10px;
    }
    .route-row {
      gap: 5px;
    }
    .route-plan {
      width: 55px;
    }
    .endpoint-icon {
      width: 22px;
      height: 22px;
    }
    .endpoint-icon .fs-icon {
      font-size: 13px;
    }
    .endpoint-copy small {
      font-size: 9px;
    }
    .endpoint-copy strong {
      font-size: 9px;
    }
    .route-arrow {
      font-size: 11px;
    }
  }
}
</style>
