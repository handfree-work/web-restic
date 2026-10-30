<template>
  <PluginCrud plugin-type="source" :title="t('octo.plugin.sourceTitle')" :description="t('octo.plugin.sourceDescription')" />
</template>

<script setup lang="ts">
defineOptions({
  name: "BackupSource"
});

import PluginCrud from "/src/views/sys/plugin/index.vue";
import { useI18n } from "/@/locales";
const { t } = useI18n();
</script>
