import { AddReq, CreateCrudOptionsRet, DelReq, EditReq, dict } from "@fast-crud/fast-crud";
import { createBackupPlan, deleteBackupPlan, getBackupPlanInfo, getBackupPlanPage, updateBackupPlan, type BackupPlan } from "./api";
import { useI18n } from "/@/locales";
function policyFromPlan(plan: BackupPlan) {
  return { ...plan, retentionPolicy: plan.keepPolicy || { type: "none", value: {} } };
}
function planFromForm(form: any) {
  const result = { ...form };
  result.keepPolicy = result.retentionPolicy || { type: "none", value: {} };
  delete result.retentionPolicy;
  return result;
}
export default function (): CreateCrudOptionsRet<BackupPlan> {
  const { t } = useI18n();
  return {
    crudOptions: {
      request: {
        pageRequest: ({ query }: any) => getBackupPlanPage({ offset: query.offset, limit: query.limit, name: query.query?.name }),
        infoRequest: ({ row, mode }: any) => {
          if (mode === "add") {
            return {};
          }
          return getBackupPlanInfo(row.id).then(policyFromPlan);
        },
        addRequest: ({ form }: AddReq<BackupPlan>) => createBackupPlan(planFromForm(form)),
        editRequest: ({ form, row }: EditReq<BackupPlan>) => updateBackupPlan(row.id, planFromForm(form)),
        delRequest: ({ row }: DelReq<BackupPlan>) => deleteBackupPlan(row.id)
      },
      form: {
        wrapper: {
          width: "1000px" //antdv对话框的宽度
        }
      },
      columns: {
        id: { title: "Id", type: "text", form: { show: false } },
        name: { title: t("octo.plan.name"), type: "text", search: { show: true }, form: { helper: t("octo.plan.nameHelper"), rules: [{ required: true, message: t("octo.plan.nameRequired") }] } },
        sourceId: {
          title: t("octo.plan.source"),
          type: "text",
          form: { component: { name: "source-selector", vModel: "modelValue" }, helper: t("octo.plan.sourceHelper"), rules: [{ required: true, message: t("octo.plan.sourceRequired") }] }
        },
        repositoryId: {
          title: t("octo.plan.repository"),
          type: "text",
          form: { component: { name: "repository-selector", vModel: "modelValue" }, helper: t("octo.plan.repositoryHelper"), rules: [{ required: true, message: t("octo.plan.repositoryRequired") }] }
        },
        repoTag: { title: t("octo.plan.repoTag"), type: "text", form: { component: { placeholder: t("octo.plan.repoTagPlaceholder") }, helper: t("octo.plan.repoTagHelper") } },
        retentionPolicy: {
          title: t("octo.plan.retention"),
          type: "text",
          form: {
            component: { name: "retention-policy", vModel: "modelValue" },
            helper: t("octo.plan.retentionHelper"),
            rules: [
              {
                validator: (_rule: unknown, value: any) => {
                  if (!value || value.type === "none") {
                    return Promise.resolve();
                  }
                  if (value.type === "time") {
                    const duration = value.value?.duration;
                    if (!duration) {
                      return Promise.reject(new Error(t("octo.plan.retentionTimeRequired")));
                    }
                    if (!/^\d+$/.test(String(duration).trim())) {
                      return Promise.reject(new Error(t("octo.plan.retentionDurationInvalid")));
                    }
                    return Promise.resolve();
                  }
                  if (!Object.values(value.value || {}).some((item) => Number(item || 0) > 0)) {
                    return Promise.reject(new Error(t("octo.plan.retentionCountRequired")));
                  }
                  return Promise.resolve();
                }
              }
            ]
          }
        },
        compression: {
          title: t("octo.plan.compression"),
          type: "dict-select",
          form: { helper: t("octo.plan.compressionHelper") },
          dict: dict({
            data: [
              { value: "auto", label: t("octo.plan.compressionOptions.auto") },
              { value: "off", label: t("octo.plan.compressionOptions.off") },
              { value: "max", label: t("octo.plan.compressionOptions.max") }
            ]
          })
        },
        schedule: {
          title: t("octo.plan.schedule"),
          type: "text",
          form: {
            component: { name: "cron-editor", vModel: "modelValue", allowEveryMin: true },
            rules: [
              { required: true, message: t("octo.plan.scheduleRequired") },
              { pattern: /^\S+(\s+\S+){4}$/, message: t("octo.plan.cronInvalid") }
            ]
          }
        },
        enabled: {
          title: t("octo.plan.enabled"),
          type: "dict-switch",
          column: { show: false },
          dict: dict({
            data: [
              { value: true, label: t("octo.plan.enableOptions.enabled") },
              { value: false, label: t("octo.plan.enableOptions.disabled") }
            ]
          })
        },
        lastStatus: {
          title: t("octo.plan.runStatus"),
          type: "dict-select",
          dict: dict({
            data: [
              { value: "pending", label: t("octo.plan.statuses.pending") },
              { value: "running", label: t("octo.plan.statuses.running") },
              { value: "success", label: t("octo.plan.statuses.success") },
              { value: "failed", label: t("octo.plan.statuses.failed") }
            ]
          }),
          form: { show: false }
        },
        createdAt: { title: t("octo.plan.createdAt"), type: "datetime", form: { show: false } }
      } as any,
      rowHandle: { fixed: "right" }
    }
  };
}
