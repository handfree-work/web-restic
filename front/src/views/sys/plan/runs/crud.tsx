import { CreateCrudOptionsRet, dict } from "@fast-crud/fast-crud";
import { Modal } from "ant-design-vue";
import { h } from "vue";
import { getBackupPlanList } from "../api";
import { getBackupRunLog, getBackupRunPage, type BackupTask, type BackupRunLogDetail } from "../api";
import { useI18n } from "/@/locales";

function formatSummaryDate(value: string) {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) {
    return value;
  }
  const pad = (part: number) => String(part).padStart(2, "0");
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())} ${pad(date.getHours())}:${pad(date.getMinutes())}:${pad(date.getSeconds())}`;
}

function formatSummaryValue(key: string, value: unknown) {
  let renderedValue = String(value);
  if ((key === "backup_start" || key === "backup_end") && typeof value === "string") {
    renderedValue = formatSummaryDate(value);
  }
  if (typeof value === "object") {
    renderedValue = JSON.stringify(value, null, 2);
  }
  return renderedValue;
}

function formatSummaryLabel(key: string, t: ReturnType<typeof useI18n>["t"]) {
  const labels: Record<string, string> = {};
  ["backup_start", "backup_end", "snapshot_id", "total_files_processed", "total_bytes_processed", "total_duration", "files_new", "files_changed", "files_unmodified", "dirs_new", "dirs_changed", "dirs_unmodified"].forEach((labelKey) => {
    labels[labelKey] = t(`octo.planRuns.summaryLabels.${labelKey}`);
  });
  return labels[key] || key;
}

function getSummaryEntries(summary: Record<string, unknown>) {
  const preferredKeys = ["backup_start", "backup_end", "snapshot_id", "total_files_processed", "total_bytes_processed", "total_duration", "files_new", "files_changed", "files_unmodified", "dirs_new", "dirs_changed", "dirs_unmodified"];
  const entries = Object.entries(summary);
  const preferredEntries = preferredKeys.filter((key) => Object.prototype.hasOwnProperty.call(summary, key)).map((key) => [key, summary[key]] as [string, unknown]);
  const preferredSet = new Set(preferredKeys);
  return preferredEntries.concat(entries.filter(([key]) => !preferredSet.has(key)));
}

function renderSummary(summary: Record<string, unknown>, t: ReturnType<typeof useI18n>["t"]) {
  const entries = getSummaryEntries(summary);
  if (entries.length === 0) {
    return h("span", { class: "backup-log-summary-empty" }, t("octo.planRuns.noSummary"));
  }
  return h(
    "div",
    { class: "backup-log-summary-grid" },
    entries.map(([key, value]) =>
      h("div", { key, class: ["backup-log-summary-item", key === "snapshot_id" && "backup-log-summary-snapshot"] }, [
        h("span", { class: "backup-log-summary-key" }, formatSummaryLabel(key, t)),
        h("span", { class: "backup-log-summary-value" }, formatSummaryValue(key, value))
      ])
    )
  );
}

function renderLogContent(logs: Array<{ id: number; level: string; message: string; createdAt: number }>) {
  return logs.map((log) => {
    const level = log.level || "INFO";
    const timestamp = new Date(log.createdAt).toLocaleString("zh-CN", { hour12: false });
    const message = log.message;
    return h("div", { key: log.id, class: `backup-log-line backup-log-level-${level.toLowerCase()}` }, [h("span", { class: "backup-log-time" }, timestamp), h("span", { class: "backup-log-level" }, level), h("span", { class: "backup-log-message" }, message)]);
  });
}

export default function (): CreateCrudOptionsRet<BackupTask> {
  const { t } = useI18n();
  const openRepository = (row: BackupTask) => {
    if (row.repositoryId) {
      window.location.hash = `#/sys/repository/${row.repositoryId}`;
    }
  };
  const loadLogDetail = async (row: BackupTask) => {
    return (await getBackupRunLog(row.id)) as BackupRunLogDetail;
  };
  const openSummary = async (row: BackupTask) => {
    const response = await loadLogDetail(row);
    const summary = response.summary || {};
    Modal.info({
      title: t("octo.planRuns.summaryTitle", { name: row.planName || t("octo.planRuns.runTitle", { id: row.id }) }),
      width: 820,
      wrapClassName: "backup-log-modal",
      content: () => h("div", { class: "backup-log-summary-dialog" }, [h("div", { class: "backup-log-summary-title" }, t("octo.planRuns.resticSummary")), renderSummary(summary, t)])
    });
  };
  const openResticLog = async (row: BackupTask) => {
    const response = await loadLogDetail(row);
    const logs = response.logs || [];
    Modal.info({
      title: t("octo.planRuns.executionLog", { name: row.planName || t("octo.planRuns.runTitle", { id: row.id }) }),
      width: 980,
      wrapClassName: "backup-log-modal",
      content: () => h("div", { class: "backup-log-modal-content" }, [h("div", { class: "backup-log-terminal" }, logs.length ? renderLogContent(logs) : t("octo.planRuns.noLogs"))])
    });
  };
  const statusDict = dict({
    data: [
      { value: "queued", label: t("octo.planRuns.statuses.queued"), color: "default" },
      { value: "running", label: t("octo.planRuns.statuses.running"), color: "processing" },
      { value: "success", label: t("octo.planRuns.statuses.success"), color: "success" },
      { value: "failed", label: t("octo.planRuns.statuses.failed"), color: "error" }
    ]
  });
  return {
    crudOptions: {
      request: {
        pageRequest: ({ query, page }: any) => {
          return getBackupRunPage({
            offset: page.offset,
            limit: page.limit,
            planId: query?.planId
          });
        }
      },
      rowHandle: {
        fixed: "right",
        width: 160,
        buttons: {
          view: { show: false },
          copy: { show: false },
          edit: { show: false },
          remove: { show: false },
          repository: {
            show: true,
            text: "",
            title: t("octo.planRuns.repositoryFiles"),
            type: "link",
            icon: "ion:folder-open-outline",
            click: ({ row }: { row: BackupTask }) => openRepository(row)
          },
          summary: {
            show: true,
            text: "",
            title: t("octo.planRuns.viewSummary"),
            type: "link",
            icon: "ion:stats-chart-outline",
            click: ({ row }: { row: BackupTask }) => openSummary(row)
          },
          log: {
            show: true,
            text: "",
            title: t("octo.planRuns.resticLogs"),
            type: "link",
            icon: "ion:document-text-outline",
            click: ({ row }: { row: BackupTask }) => openResticLog(row)
          }
        }
      },
      columns: {
        id: { title: "Id", type: "text", column: { width: 70 } },
        planId: {
          title: t("octo.planRuns.plan"),
          type: "dict-select",
          search: { show: true },
          dict: dict({
            value: "id",
            label: "name",
            getData: async () => getBackupPlanList()
          }),
          column: { show: false }
        },
        planName: { title: t("octo.planRuns.plan"), type: "text", column: { width: 150 } },
        progress: { title: t("octo.planRuns.progress"), type: "number", column: { width: 150, component: { name: "a-progress", vModel: "percent", size: "small" } } },
        stage: { title: t("octo.planRuns.stage"), type: "text", column: { width: 100 } },
        status: {
          title: t("octo.planRuns.status"),
          type: "dict-select",
          search: { show: true },
          dict: statusDict,
          column: {
            width: 120,
            cellRender: ({ value, row }: any) => {
              return (
                <div class="flex items-center">
                  <fs-values-format modelValue={value} dict={statusDict}></fs-values-format>
                  {value === "failed" && (
                    <a-tooltip class="ml-2" title={row.error}>
                      <fs-icon icon="bx:error-circle" size={16}></fs-icon>
                    </a-tooltip>
                  )}
                </div>
              );
            }
          }
        },
        startedAt: { title: t("octo.planRuns.startedAt"), type: "datetime", column: { width: 155 } },
        finishedAt: { title: t("octo.planRuns.finishedAt"), type: "datetime", column: { width: 155 } },
        error: {
          title: t("octo.planRuns.error"),
          type: "text",
          column: {
            show: false
          }
        }
      } as any
    }
  };
}
