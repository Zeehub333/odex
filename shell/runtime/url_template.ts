export type RexResourceKind = "reports" | "docs" | "records";

export type RexUrlTemplate =
  | {
      kind: "app";
      pkgName: string;
      appName: string;
      pageName: string;
      params?: Record<string, string | string[]>;
    }
  | {
      kind: "workspace";
      pkgName: string;
      workspaceName: string;
      resourceKind: RexResourceKind;
      resourceIdOrSubpath: string[];
      params?: Record<string, string | string[]>;
    };

export type ParsedRexUrl = {
  kind: "app" | "workspace";
  segments: string[];
  params: URLSearchParams;
  pkgName: string;
  name: string;
  pageName?: string;
  resourceKind?: RexResourceKind;
  resourceIdOrSubpath?: string[];
  hash?: string;
};

export type RexUrlDiagnostic = {
  code: "UI-E021" | "UI-E020" | "UNC-E011";
  messageAr: string;
};

export type RexUrlParseResult =
  | { ok: true; value: ParsedRexUrl }
  | { ok: false; diagnostic: RexUrlDiagnostic };

export interface RexUrlOptions {
  allowedResourceKinds?: readonly RexResourceKind[];
  allowHashParams?: boolean;
}

const DEFAULT_RESOURCE_KINDS: readonly RexResourceKind[] = [
  "reports",
  "docs",
  "records",
];

const NAME_PATTERN = /^[A-Za-z0-9][A-Za-z0-9_-]*$/;

function normalizeName(value: unknown, field: string): string {
  if (typeof value !== "string") {
    throw new Error(`${field} is required`);
  }
  const normalized = value.trim();
  if (!NAME_PATTERN.test(normalized)) {
    throw new Error(`Invalid ${field}`);
  }
  if (normalized === ".." || normalized === ".") {
    throw new Error(`Unsafe ${field}`);
  }
  if (/[%\\/\s]/.test(normalized)) {
    throw new Error(`Unsafe ${field}`);
  }
  return normalized;
}

function normalizePkgName(pkgName: string): string {
  const normalized = normalizeName(pkgName, "pkgName");
  return normalized;
}

function normalizeResourceSubpath(parts: string[]): string[] {
  return parts.map((part) => {
    const normalized = normalizeName(part, "resource subpath");
    if (normalized.includes("..")) {
      throw new Error("Unsafe resource subpath");
    }
    return normalized;
  });
}

function normalizeParams(params?: Record<string, string | string[]>): URLSearchParams {
  const normalized = new URLSearchParams();
  if (!params) return normalized;

  for (const key of Object.keys(params).sort((a, b) => a.localeCompare(b))) {
    const value = params[key];
    if (Array.isArray(value)) {
      for (const item of value) normalized.append(key, String(item));
    } else {
      normalized.set(key, String(value));
    }
  }
  return normalized;
}

function sortedSearchParams(params: URLSearchParams): URLSearchParams {
  const entries = [...params.entries()].sort(([aKey, aValue], [bKey, bValue]) => {
    const keyCompare = aKey.localeCompare(bKey);
    return keyCompare === 0 ? aValue.localeCompare(bValue) : keyCompare;
  });
  const sorted = new URLSearchParams();
  for (const [key, value] of entries) sorted.append(key, value);
  return sorted;
}

export function buildRexUrl(input: RexUrlTemplate, baseUrl = ""): string {
  const pkgName = normalizePkgName(input.pkgName);

  let segments: string[];
  if (input.kind === "app") {
    segments = [
      pkgName,
      normalizeName(input.appName, "appName"),
      normalizeName(input.pageName, "pageName"),
    ];
  } else {
    if (!DEFAULT_RESOURCE_KINDS.includes(input.resourceKind)) {
      throw new Error("Resource kind is not allowed");
    }
    if (input.resourceIdOrSubpath.length === 0) {
      throw new Error("resourceIdOrSubpath is required");
    }
    segments = [
      pkgName,
      normalizeName(input.workspaceName, "workspaceName"),
      input.resourceKind,
      ...normalizeResourceSubpath(input.resourceIdOrSubpath),
    ];
  }

  const path = `/${segments.join("/")}`;
  const params = sortedSearchParams(normalizeParams(input.params));
  const query = params.toString();
  return `${baseUrl.replace(/\/+$/, "")}${path}${query ? `?${query}` : ""}`;
}

export function buildFolderDrivenAppUrl(
  pkgFolderName: string,
  appFolderName: string,
  pageFileName: string,
  params?: Record<string, string | string[]>,
): string {
  const pageName = pageFileName.replace(/\.xaml$/i, "");
  return buildRexUrl({
    kind: "app",
    pkgName: pkgFolderName,
    appName: appFolderName,
    pageName,
    params,
  });
}

export function buildFolderDrivenWorkspaceUrl(
  pkgFolderName: string,
  workspaceFolderName: string,
  resourceKind: RexResourceKind,
  resourceIdOrSubpath: string[],
  params?: Record<string, string | string[]>,
): string {
  return buildRexUrl({
    kind: "workspace",
    pkgName: pkgFolderName,
    workspaceName: workspaceFolderName,
    resourceKind,
    resourceIdOrSubpath,
    params,
  });
}

export function parseRexUrl(
  rawUrl: string,
  options: RexUrlOptions = {},
): RexUrlParseResult {
  const allowedKinds = options.allowedResourceKinds ?? DEFAULT_RESOURCE_KINDS;
  const rawPath = rawUrl.split(/[?#]/, 1)[0];
  const preNormalizedSegments = rawPath.split("/").filter(Boolean);
  if (preNormalizedSegments.some((segment) => segment === "." || segment === "..")) {
    return {
      ok: false,
      diagnostic: { code: "UI-E020", messageAr: "المسار يحتوي مرجعًا غير آمن مثل .. أو ." },
    };
  }
  if (preNormalizedSegments.some((segment) =>
    ["modal", "dir", "mode", "q", "diag", "severity"].includes(segment.toLowerCase()),
  )) {
    return {
      ok: false,
      diagnostic: { code: "UI-E020", messageAr: "تمت إضافة باراميتر إلى مقاطع المسار؛ الصيغة الصحيحة تستخدم query فقط." },
    };
  }

  let url: URL;
  try {
    url = rawUrl.startsWith("http://") || rawUrl.startsWith("https://")
      ? new URL(rawUrl)
      : new URL(rawUrl, "https://rex.local");
  } catch {
    return {
      ok: false,
      diagnostic: { code: "UNC-E011", messageAr: "تعذر تحليل عنوان URL." },
    };
  }

  const rawSegments = url.pathname.split("/").filter(Boolean);
  if (rawSegments.some((segment) => segment === "." || segment === "..")) {
    return {
      ok: false,
      diagnostic: { code: "UI-E020", messageAr: "المسار يحتوي مرجعًا غير آمن مثل .. أو ." },
    };
  }

  if (rawSegments.length < 3) {
    return {
      ok: false,
      diagnostic: { code: "UI-E021", messageAr: "صيغة REX URL غير مكتملة." },
    };
  }

  const first = rawSegments[0];
  if (!NAME_PATTERN.test(first)) {
    return {
      ok: false,
      diagnostic: { code: "UI-E021", messageAr: "جزء الحزمة يجب أن يحتوي اسم مجلد آمنًا." },
    };
  }

  const pkgName = normalizePkgName(first);
  const params = sortedSearchParams(url.searchParams);
  const hash = options.allowHashParams ? url.hash.replace(/^#/, "") : undefined;

  if (rawSegments.length === 3) {
    const [, appName, pageName] = rawSegments;
    if (!NAME_PATTERN.test(appName) || !NAME_PATTERN.test(pageName)) {
      return {
        ok: false,
        diagnostic: { code: "UI-E020", messageAr: "اسم التطبيق أو الصفحة يحتوي أحرفًا غير مسموحة." },
      };
    }
    return {
      ok: true,
      value: {
        kind: "app",
        segments: rawSegments,
        params: new URLSearchParams(params),
        pkgName,
        name: appName,
        pageName,
        hash,
      },
    };
  }

  const [, workspaceName, resourceKind, ...resourceParts] = rawSegments;
  if (!allowedKinds.includes(resourceKind as RexResourceKind)) {
    return {
      ok: false,
      diagnostic: { code: "UI-E020", messageAr: "نوع المورد غير مسموح في مسار workspace." },
    };
  }
  if (!NAME_PATTERN.test(workspaceName) || resourceParts.length === 0) {
    return {
      ok: false,
      diagnostic: { code: "UI-E021", messageAr: "معرّف workspace أو المورد غير مكتمل." },
    };
  }
  if (resourceParts.some((part) => !NAME_PATTERN.test(part))) {
    return {
      ok: false,
      diagnostic: { code: "UI-E020", messageAr: "مقطع المورد يحتوي أحرفًا غير مسموحة." },
    };
  }

  return {
    ok: true,
    value: {
      kind: "workspace",
      segments: rawSegments,
      params: new URLSearchParams(params),
      pkgName,
      name: workspaceName,
      resourceKind: resourceKind as RexResourceKind,
      resourceIdOrSubpath: resourceParts,
      hash,
    },
  };
}

export function replaceRexUrlParams(
  rawUrl: string,
  updates: Record<string, string | null>,
): string {
  const parsed = parseRexUrl(rawUrl);
  if (!parsed.ok) throw new Error(parsed.diagnostic.messageAr);
  const value = parsed.value;
  const params = new URLSearchParams(value.params);
  for (const [key, value] of Object.entries(updates)) {
    if (value === null) params.delete(key);
    else params.set(key, value);
  }
  const sorted = sortedSearchParams(params);
  const path = `/${value.segments.join("/")}`;
  const query = sorted.toString();
  return `${path}${query ? `?${query}` : ""}${value.hash ? `#${value.hash}` : ""}`;
}

export function replaceRexUrlState(
  updates: Record<string, string | null>,
): void {
  if (typeof window === "undefined" || typeof history === "undefined") {
    throw new Error("Browser History API is unavailable");
  }
  const nextUrl = replaceRexUrlParams(
    `${window.location.pathname}${window.location.search}${window.location.hash}`,
    updates,
  );
  window.history.replaceState(window.history.state, "", nextUrl);
}
