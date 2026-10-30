<script setup lang="ts">
import { useRouter } from "vue-router";
import { useI18n } from "/@/locales";

defineOptions({ name: "SiteException404" });

const router = useRouter();
const { t } = useI18n();
function toHome() {
  router.push({ path: "/" });
}
</script>
<template>
  <a-result status="404" title="404" :sub-title="t('octo.error.notFound')">
    <template #extra>
      <a-button type="primary" @click="toHome">{{ t("octo.error.backHome") }}</a-button>
    </template>
  </a-result>
</template>
