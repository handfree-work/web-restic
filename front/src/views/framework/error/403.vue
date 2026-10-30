<script setup lang="ts">
import { useRouter } from "vue-router";
import { useI18n } from "/@/locales";

defineOptions({ name: "SiteException403" });

const router = useRouter();
const { t } = useI18n();
function toHome() {
  router.push({ path: "/" });
}
</script>

<template>
  <a-result status="403" title="403" :sub-title="t('octo.error.forbidden')">
    <template #extra>
      <a-button type="primary" @click="toHome">{{ t("octo.error.backHome") }}</a-button>
    </template>
  </a-result>
</template>
