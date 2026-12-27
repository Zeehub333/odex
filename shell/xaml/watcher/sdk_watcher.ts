import { watch } from "node:fs";
import type { FSWatcher } from "node:fs";
import { existsSync } from "node:fs";

export type SDKWatchEvent = "add" | "change" | "remove";

export type SDKWatchListener = (event: SDKWatchEvent, path: string) => void;

export type SDKWatcherHandle = {
  stop: () => void;
};

export function watchSDKComponents(
  componentsPath: string,
  listener: SDKWatchListener,
): SDKWatcherHandle {
  let watcher: FSWatcher | undefined;

  try {
    watcher = watch(componentsPath, { recursive: true }, (eventType, filename) => {
      if (!filename) return;
      if (!/\.(?:ts|tsx|json)$/.test(filename)) return;
      const event: SDKWatchEvent =
        eventType === "rename"
          ? (existsSync(`${componentsPath}/${filename}`) ? "add" : "remove")
          : "change";
      listener(event, `${componentsPath}/${filename}`);
    });
  } catch {
    return { stop: () => undefined };
  }

  return {
    stop: () => watcher?.close(),
  };
}
