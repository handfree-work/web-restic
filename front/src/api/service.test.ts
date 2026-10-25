import { describe, expect, it } from "vitest";

import { handleExpiredLogin, unpackResponseData } from "./response";

describe("响应数据解包", () => {
  it("解包 Go 后端的 data 响应", () => {
    expect(unpackResponseData({ data: { token: "jwt" } })).toEqual({ token: "jwt" });
  });

  it("保持 mock 接口的 code: 0 响应兼容", () => {
    expect(unpackResponseData({ code: 0, data: { token: "jwt" } })).toEqual({ token: "jwt" });
  });

  it("在请求方显式要求时保留完整 mock 响应", () => {
    const response = { code: 0, data: { token: "jwt" } };
    expect(unpackResponseData(response, false)).toBe(response);
  });

  it("后端提示登录状态已过期时退出并跳转登录页", () => {
    let logoutCount = 0;
    const logout = () => logoutCount++;

    expect(handleExpiredLogin({ code: 401, message: "登录状态已过期" }, logout)).toBe(true);
    expect(logoutCount).toBe(1);
  });

  it("普通业务错误不触发退出", () => {
    let logoutCount = 0;
    const logout = () => logoutCount++;

    expect(handleExpiredLogin({ code: 500, message: "操作失败" }, logout)).toBe(false);
    expect(logoutCount).toBe(0);
  });
});
