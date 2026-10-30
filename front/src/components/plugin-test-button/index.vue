<template>
  <a-button class="plugin-test-button" type="primary" :loading="loading" :disabled="!form" @click="test">
    {{ text }}
  </a-button>
</template>

<script setup lang="tsx">
defineOptions({
  name: "PluginTestButton"
});

import { message } from "ant-design-vue";
import { inject, ref } from "vue";
import { executePluginInstanceAction } from "/src/views/sys/plugin/plugin-api";

const props = withDefaults(defineProps<{ action: string; text?: string; pluginName?: string; pluginType?: string }>(), { text: "测试" });
const loading = ref(false);
const getScope = inject<() => { form?: Record<string, any> }>("get:scope");
const form = getScope?.()?.form;

async function test() {
  if (!form || loading.value) {
    return;
  }
  loading.value = true;
  try {
    await executePluginInstanceAction({
      form,
      params: {},
      pluginName: props.pluginName || String(form.pluginName || ""),
      pluginType: props.pluginType || String(form.pluginType || ""),
      actionName: props.action
    });
    message.success("测试成功");
  } catch (error: any) {
    message.error(error?.message || "测试失败");
  } finally {
    loading.value = false;
  }
}
</script>

<style lang="less">
.plugin-test-button {
  min-width: 96px;
}
</style>
