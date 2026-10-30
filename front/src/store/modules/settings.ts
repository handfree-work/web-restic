import { defineStore } from "pinia";

export const useSettingStore = defineStore("settings", {
  state: () => ({ version: "" }),
  actions: {
    setVersion(version: string) {
      this.version = version;
    }
  }
});
