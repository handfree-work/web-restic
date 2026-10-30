<template>
  <PluginCrud plugin-type="repository" :title="t('octo.plugin.repositoryTitle')" :description="t('octo.plugin.repositoryDescription')" />
</template>

<script setup lang="ts">
defineOptions({
  name: "BackupRepository"
});

import PluginCrud from "/@/views/sys/plugin/index.vue";
import { useI18n } from "/@/locales";
const { t } = useI18n();
</script>
