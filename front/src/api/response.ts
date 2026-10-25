import { errorCreate } from "./tools";

export function handleExpiredLogin(response: any, logout: () => void): boolean {
  const message = response?.message || response?.msg || response?.error;
  if (typeof message !== "string" || (!message.includes("登录状态已过期") && !message.includes("未登录或登录已过期"))) {
    return false;
  }

  logout();
  return true;
}

/** 解包后端统一业务响应 envelope。 */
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
  }

  errorCreate(`非标准返回：${dataAxios}`);
}
