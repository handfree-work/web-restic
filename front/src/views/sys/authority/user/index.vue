<template>
  <fs-page>
    <template #header
      ><div class="title">{{ t("octo.user.title") }}</div></template
    >
    <fs-crud ref="crudRef" v-bind="crudBinding" />
  </fs-page>
</template>
<script lang="ts">
import { defineComponent, onMounted } from "vue";
import { useFs } from "@fast-crud/fast-crud";
import createCrudOptions from "./crud";
import { useI18n } from "/@/locales";
export default defineComponent({
  name: "AuthorityUser",
  setup() {
    const { t } = useI18n();
    const { crudBinding, crudRef, crudExpose } = useFs({ createCrudOptions });
    onMounted(() => crudExpose.doRefresh());
    return { crudBinding, crudRef, t };
  }
});
</script>
