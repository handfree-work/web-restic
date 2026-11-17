export function formatRunDuration(startedAt?: number, finishedAt?: number, status?: string, now = Date.now(), locale = "zh-CN"): string {
  if (!startedAt || (status !== "running" && !finishedAt)) {
    return "";
  }

  const elapsedSeconds = Math.max(0, Math.floor(((finishedAt || now) - startedAt) / 1000));
  const hours = Math.floor(elapsedSeconds / 3600);
  const minutes = Math.floor((elapsedSeconds % 3600) / 60);
  const seconds = elapsedSeconds % 60;
  const isChinese = locale.startsWith("zh");

  if (hours > 0) {
    return isChinese ? `${hours} 小时 ${minutes} 分` : `${hours} hr ${minutes} min`;
  }
  if (minutes > 0) {
    return isChinese ? `${minutes} 分 ${String(seconds).padStart(2, "0")} 秒` : `${minutes} min ${String(seconds).padStart(2, "0")} sec`;
  }
  return isChinese ? `${seconds} 秒` : `${seconds} sec`;
}
