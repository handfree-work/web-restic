<template>
  <fs-page class="audit-log-page">
    <template #header
      ><div class="title">{{ t("octo.audit.title") }}</div></template
    >
    <fs-crud ref="crudRef" v-bind="crudBinding" />
  </fs-page>
</template>
<script setup lang="ts">
import { onMounted } from "vue";
import { useFs } from "@fast-crud/fast-crud";
import { createCrudOptions } from "./crud";
import { useI18n } from "/@/locales";
const { t } = useI18n();
const { crudBinding, crudRef, crudExpose } = useFs({ createCrudOptions });
onMounted(() => crudExpose.doRefresh());
defineOptions({ name: "AuditLog" });
</script>
<style lang="less">
.audit-log-page {
}
</style>
