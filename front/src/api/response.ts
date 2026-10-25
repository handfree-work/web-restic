import { errorCreate } from "./tools";

export function handleExpiredLogin(response: any, logout: () => void): boolean {
  const message = response?.message || response?.msg || response?.error;
  if (typeof message !== "string" || !message.includes("登录状态已过期")) {
    return false;
  }

  logout();
  return true;
}

/** 解包项目后端和旧 mock 共同使用的响应 envelope。 */
export function unpackResponseData(dataAxios: any, unpack = true, onLoginExpired?: () => void): any {
  if (!unpack) {
    return dataAxios;
  }

  if (dataAxios && typeof dataAxios === "object" && "code" in dataAxios) {
    if (dataAxios.code === 0) {
      return dataAxios.data;
    }
    if (onLoginExpired) {
      handleExpiredLogin(dataAxios, onLoginExpired);
    }
    errorCreate(`${dataAxios.message || dataAxios.msg || "请求失败"}`);
    return dataAxios;
  }

  if (dataAxios && typeof dataAxios === "object" && "data" in dataAxios) {
    return dataAxios.data;
  }

  errorCreate(`非标准返回：${dataAxios}`);
  return dataAxios;
}
