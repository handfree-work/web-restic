import LayoutPass from "/@/layout/layout-pass.vue";
import BasicLayout from "/@/vben/layouts/basic/layout.vue";

export const sysResources = [
  {
    title: "octo.nav.system",
    name: "sys",
    path: "/sys",
    redirect: "/sys/authority",
    meta: {
      icon: "ion:settings-outline",
      permission: "sys"
    },
    children: [
      {
        title: "octo.nav.user",
        name: "user",
        meta: {
          icon: "ion:person-outline",
          // 用户管理属于管理员功能，管理员角色可访问所有更低级别权限。
          permission: "admin"
        },
        path: "/sys/authority/user",
        component: "/sys/authority/user/index.vue"
      },
      {
        title: "octo.nav.access",
        name: "access",
        meta: { icon: "ion:key-outline", permission: "read" },
        path: "/sys/access",
        component: "/sys/access/index.vue"
      },
      {
        title: "octo.nav.repository",
        name: "repository",
        meta: { icon: "ion:server-outline", permission: "read" },
        path: "/sys/repository",
        component: "/sys/repository/index.vue"
      },
      { title: "octo.nav.repositoryDetail", name: "repository-detail", meta: { hideInMenu: true, permission: "read" }, path: "/sys/repository/:id", component: "/sys/repository/detail.vue" },
      {
        title: "octo.nav.source",
        name: "source",
        meta: { icon: "ion:folder-open-outline", permission: "read" },
        path: "/sys/source",
        component: "/sys/source/index.vue"
      },
      {
        title: "octo.nav.plan",
        name: "plan",
        meta: { icon: "ion:calendar-outline", permission: "read" },
        path: "/sys/plan",
        component: "/sys/plan/index.vue"
      },
      {
        title: "octo.nav.planFlow",
        name: "plan-flow",
        meta: { icon: "ion:git-network-outline", permission: "read" },
        path: "/sys/plan/flow",
        component: "/sys/plan/flow/index.vue"
      },
      {
        title: "octo.nav.planRuns",
        name: "plan-runs",
        meta: { icon: "ion:document-text-outline", permission: "read" },
        path: "/sys/plan/runs",
        component: "/sys/plan/runs/index.vue"
      },
      {
        title: "octo.nav.restoreTask",
        name: "restore-task",
        meta: { icon: "ion:arrow-undo-outline", permission: "read" },
        path: "/sys/restore-task",
        component: "/sys/restore-task/index.vue"
      },
      {
        title: "octo.nav.audit",
        name: "audit",
        meta: { icon: "ion:list-outline", permission: "read" },
        path: "/sys/audit",
        component: "/sys/audit/index.vue"
      }
    ]
  }
];

export default sysResources;
