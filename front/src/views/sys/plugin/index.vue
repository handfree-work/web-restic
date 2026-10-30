<template>
  <fs-page class="component-plugin">
    <template #header>
      <div class="title">
        {{ title }}
        <span class="sub">{{ description }}</span>
      </div>
    </template>
    <a-alert v-if="errorMessage" type="error" :message="errorMessage" show-icon closable @close="errorMessage = ''" />
    <fs-crud v-if="metadata.length" ref="crudRef" v-bind="crudBinding" />
    <a-spin v-else :spinning="loading" />
  </fs-page>
</template>

<script setup lang="ts">
defineOptions({
  name: "BackupPlugin"
});

import { computed, nextTick, onMounted, ref } from "vue";
import { useFsAsync, useFsRef } from "@fast-crud/fast-crud";
import createCrudOptions from "./crud";
import type { PluginMetadata } from "./plugin-api";
import { usePluginDefineStore } from "/src/store/modules/plugin-define";
import { useI18n } from "/@/locales";
const { t } = useI18n();

const props = defineProps<{ pluginType: string; title?: string; description?: string }>();
const title = computed(() => props.title || t("octo.plugin.defaultTitle"));
const description = computed(() => props.description || t("octo.plugin.defaultDescription"));
const metadata = ref<PluginMetadata[]>([]);
const loading = ref(true);
const errorMessage = ref("");
const { crudBinding, crudRef } = useFsRef();
const pluginDefineStore = usePluginDefineStore();
const exposedCrud = ref<any>();
defineExpose({
  openAdd: async () => exposedCrud.value?.openAdd({ row: {} }),
  openEdit: async (row: any) => exposedCrud.value?.openEdit({ row }),
  remove: async (row: any) => exposedCrud.value?.doRemove({ row })
});

onMounted(async () => {
  try {
    const allDefines = await pluginDefineStore.init();
    metadata.value = allDefines.filter((define) => define.type === props.pluginType);
    await nextTick();
    const { crudExpose } = await useFsAsync({
      crudBinding,
      crudRef,
      createCrudOptions,
      context: { pluginType: props.pluginType, metadata: metadata.value }
    });
    exposedCrud.value = crudExpose;
    await crudExpose.doRefresh();
  } catch (error: any) {
    errorMessage.value = error?.message || t("octo.plugin.loadDefinitionFailed");
  } finally {
    loading.value = false;
  }
});
</script>

<style lang="less"></style>
