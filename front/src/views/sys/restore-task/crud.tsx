import { CreateCrudOptionsRet, DelReq, dict } from "@fast-crud/fast-crud";
import { Modal } from "ant-design-vue";
import { h } from "vue";
import { deleteRestoreTask, getRestoreTaskLog, getRestoreTaskPage, type RestoreTask } from "./api";
import { useI18n } from "/@/locales";

function renderLogContent(logs: Array<{ id: number; level: string; message: string; createdAt: number }>) {
  return logs.map((log) => {
    const level = log.level || "INFO";
    const timestamp = new Date(log.createdAt).toLocaleString("zh-CN", { hour12: false });
    const message = log.message;
    return h("div", { key: log.id, class: `restore-task-log-line restore-task-log-level-${level.toLowerCase()}` }, [
      h("span", { class: "restore-task-log-time" }, timestamp),
      h("span", { class: "restore-task-log-level" }, level),
      h("span", { class: "restore-task-log-message" }, message)
    ]);
  });
}

export default function (): CreateCrudOptionsRet<RestoreTask> {
  const { t } = useI18n();
  const showLog = async (row: RestoreTask) => {
    const result = (await getRestoreTaskLog(row.id)) as { logs?: Array<{ id: number; level: string; message: string; createdAt: number }> };
    Modal.info({
      title: t("octo.restoreTask.logTitle", { id: row.id }),
      width: 980,
      wrapClassName: "restore-task-log-modal",
      content: h("div", { class: "restore-task-log-terminal" }, result.logs?.length ? renderLogContent(result.logs) : t("octo.restoreTask.noLogs"))
    });
  };
  const statusDict = dict({
    data: [
      { value: "queued", label: t("octo.restoreTask.statuses.queued"), color: "default" },
      { value: "running", label: t("octo.restoreTask.statuses.running"), color: "processing" },
      { value: "success", label: t("octo.restoreTask.statuses.success"), color: "success" },
      { value: "failed", label: t("octo.restoreTask.statuses.failed"), color: "error" }
    ]
  });
  return {
    crudOptions: {
      request: { pageRequest: ({ query, page }: any) => getRestoreTaskPage({ offset: page.offset, limit: page.limit, status: query?.status }), delRequest: ({ row }: DelReq<RestoreTask>) => deleteRestoreTask(row.id) },
      columns: {
        id: { title: "Id", type: "text", column: { width: 70 } },
        title: { title: t("octo.restoreTask.restoreTitle"), type: "text", column: { width: 220 } },
        snapshotId: {
          title: t("octo.restoreTask.snapshotId"),
          type: "text",
          column: {
            width: 180,
            cellRender: ({ value }: { value: string }) => h("a-typography-text", { ellipsis: { tooltip: value }, copyable: { text: value }, class: "restore-task-snapshot-id" }, () => value)
          }
        },
        repositoryName: { title: t("octo.restoreTask.repository"), type: "text", column: { width: 150 } },
        targetAccessName: { title: t("octo.restoreTask.targetHost"), type: "text", column: { width: 150 } },
        targetPath: { title: t("octo.restoreTask.targetPath"), type: "text" },
        progress: { title: t("octo.restoreTask.progress"), type: "number", column: { width: 130, component: { name: "a-progress", vModel: "percent", size: "small" } } },
        stage: { title: t("octo.restoreTask.stage"), type: "text", column: { width: 120 } },
        status: {
          title: t("octo.restoreTask.status"),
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
        error: { title: t("octo.restoreTask.error"), type: "text", column: { width: 220, show: false } },
        startedAt: { title: t("octo.restoreTask.startedAt"), type: "datetime", column: { width: 155 } },
        finishedAt: { title: t("octo.restoreTask.finishedAt"), type: "datetime", column: { width: 155 } }
      } as any,
      rowHandle: {
        fixed: "right",
        width: 130,
        buttons: {
          view: { show: false },
          edit: { show: false },
          copy: { show: false },
          log: { text: "", title: t("octo.restoreTask.viewLog"), type: "link", icon: "ion:document-text-outline", click: ({ row }: { row: RestoreTask }) => showLog(row) }
        }
      }
    }
  };
}
