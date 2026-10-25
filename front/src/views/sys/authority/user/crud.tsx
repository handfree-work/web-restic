import { AddReq, CreateCrudOptionsProps, CreateCrudOptionsRet, DelReq, dict, EditReq } from "@fast-crud/fast-crud";
import { createUser, deleteUser, getUserList, updateUser } from "./api";
import { useI18n } from "/@/locales";

export default function (_props: CreateCrudOptionsProps): CreateCrudOptionsRet {
  const { t } = useI18n();
  return {
    crudOptions: {
      request: {
        pageRequest: getUserList,
        addRequest: async ({ form }: AddReq) => createUser({ ...form, role: form.role || "read" }),
        editRequest: async ({ form, row }: EditReq) => updateUser(row.id, form),
        delRequest: async ({ row }: DelReq) => deleteUser(row.id)
      },
      rowHandle: { fixed: "right" },
      columns: {
        id: { title: t("octo.user.id"), type: "text", form: { show: false }, column: { width: 80 } },
        username: { title: t("octo.user.username"), type: "text", search: { show: true }, form: { rules: [{ required: true, message: t("octo.user.usernameRequired") }] }, editForm: { component: { disabled: true } } },
        password: {
          title: t("octo.user.password"),
          type: "text",
          column: { show: false },
          form: { rules: [{ min: 6, message: t("octo.user.passwordMin") }], component: { showPassword: true }, helper: t("octo.user.passwordHelper") }
        },
        nickName: { title: t("octo.user.nickname"), type: "text" },
        role: {
          title: t("octo.user.role"),
          type: "dict-select",
          dict: dict({
            data: [
              { value: "admin", label: t("octo.user.roles.admin") },
              { value: "write", label: t("octo.user.roles.write") },
              { value: "read", label: t("octo.user.roles.read") }
            ]
          }),
          form: { rules: [{ required: true, message: t("octo.user.roleRequired") }] }
        },
        createdAt: { title: t("octo.user.createdAt"), type: "datetime", form: { show: false } }
      }
    }
  };
}
