import { describe, expect, it, vi } from "vitest";

import { handleExpiredLogin, unpackResponseData } from "./response";

vi.mock("./tools", () => ({
  errorCreate: (message: string) => {
    throw new Error(message);
  }
}));

describe("响应数据解包", () => {
  it("解包带 code 的后端响应", () => {
    expect(unpackResponseData({ code: 0, data: { token: "jwt" } })).toEqual({ token: "jwt" });
  });

  it("拒绝缺少 code 的业务响应", () => {
    expect(() => unpackResponseData({ data: { token: "jwt" } })).toThrow("非标准返回");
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

  it("后端提示未登录或登录已过期时退出并跳转登录页", () => {
    let logoutCount = 0;
    const logout = () => logoutCount++;

    expect(handleExpiredLogin({ code: 401, message: "未登录或登录已过期" }, logout)).toBe(true);
    expect(logoutCount).toBe(1);
  });

  it("解包后端登录失效响应时触发登出并继续拒绝请求", () => {
    let logoutCount = 0;

    expect(() => unpackResponseData({ code: 401, message: "未登录或登录已过期" }, true, () => logoutCount++)).toThrow("未登录或登录已过期");
    expect(logoutCount).toBe(1);
  });

  it("普通业务错误不触发退出", () => {
    let logoutCount = 0;
    const logout = () => logoutCount++;

    expect(handleExpiredLogin({ code: 500, message: "操作失败" }, logout)).toBe(false);
    expect(logoutCount).toBe(0);
  });
});
