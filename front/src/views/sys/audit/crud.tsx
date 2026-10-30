import { CreateCrudOptionsRet } from "@fast-crud/fast-crud";
import { getAuditLogPage, type AuditLog } from "./api";
import { useI18n } from "/@/locales";
export function createCrudOptions(): CreateCrudOptionsRet<AuditLog> {
  const { t } = useI18n();
  return {
    crudOptions: {
      request: {
        pageRequest: ({ query, page }: any) => {
          return getAuditLogPage({ offset: page.offset, limit: page.limit, username: query?.username, path: query?.path });
        }
      },
      rowHandle: { show: false },
      columns: {
        id: { title: "Id", type: "text", column: { width: 100 } },
        operation: { title: t("octo.audit.operation"), type: "text", column: { width: 400 } },
        username: { title: t("octo.audit.username"), type: "text", search: { show: true }, column: { width: 150 } },
        path: { title: t("octo.audit.path"), type: "text", search: { show: true }, column: { width: 250 } },
        ip: { title: t("octo.audit.ip"), type: "text", column: { width: 150 } },
        duration: { title: t("octo.audit.duration"), type: "number" },
        createdAt: { title: t("octo.audit.createdAt"), type: "datetime" }
      } as any
    }
  };
}
