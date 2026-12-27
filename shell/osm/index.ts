export interface OSMPackage {
  name: string;
  url?: string;
}

export interface OSMHeader {
  name: string;
  url?: string;
}

export interface OSMDatabase {
  name: string;
  engine: string;
  host: string;
  port?: string;
  username?: string;
  password?: string;
  instant?: string;
  metadata?: Record<string, string>;
}

export interface OSMApplication {
  name: string;
  packageId: string;
  iconSrc?: string;
  version: string;
  description?: string;
  author?: string;
  entry: string;
  metadata?: Record<string, string>;
}

export type OSMCommand =
  | "run"
  | "setup"
  | "update"
  | "create-package"
  | "read-package"
  | "update-package"
  | "delete-package"
  | "create-header"
  | "read-header"
  | "update-header"
  | "delete-header"
  | "create-db"
  | "read-db"
  | "update-db"
  | "delete-db"
  | "create-app"
  | "read-app"
  | "update-app"
  | "delete-app"
  | "list-packages"
  | "list-headers"
  | "list-dbs"
  | "list-apps"
  | "test-db";

import { spawnSync } from "node:child_process";
import { existsSync } from "node:fs";
import { resolve } from "node:path";

const cwd = process.cwd();
const rexRoot = existsSync(resolve(cwd, "core", "osm", "main.go"))
  ? cwd
  : resolve(cwd, "..");

const result = spawnSync("go", ["run", "./core/osm", ...process.argv.slice(2)], {
  cwd: rexRoot,
  stdio: "inherit",
});

if (result.error) {
  console.error(`OSM could not start: ${result.error.message}`);
  process.exit(1);
}

process.exit(result.status ?? 1);
