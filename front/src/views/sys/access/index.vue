<template>
  <PluginCrud plugin-type="access" :title="t('octo.plugin.accessTitle')" :description="t('octo.plugin.accessDescription')" />
</template>

<script setup lang="ts">
defineOptions({
  name: "AccessManager"
});

import PluginCrud from "/@/views/sys/plugin/index.vue";
import { useI18n } from "/@/locales";
const { t } = useI18n();
</script>
