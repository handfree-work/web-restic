import { request } from "/@/api/service";

export interface PublicSetting {
  app: { version: string };
}

export function getPublicSetting() {
  return request<PublicSetting>({ url: "/api/setting/get", method: "post" });
}
