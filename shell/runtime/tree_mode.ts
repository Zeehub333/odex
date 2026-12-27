import {
  createLogicDiagnostic,
  type DiagnosticItem,
} from "../../packages/shared/diagnostics/contracts";
import {
  createDefaultTreeGridSpec,
  type TreeGridSpec,
} from "../../packages/uisdk/components/data-forms/TreeGrid";

export const PARENT_FIELD_PRIORITY = [
  "parent_id",
  "parent",
  "p_id",
  "pid",
] as const;

export const PRIMARY_KEY_CANDIDATES = ["id", "key", "code"] as const;

export interface TreeDetectionResult {
  detected: boolean;
  parentField?: string;
  primaryKeyField: string;
}

export interface TreeNode<T extends Record<string, unknown> = Record<string, unknown>> {
  id: string;
  parentId: string | null;
  record: T;
  children: TreeNode<T>[];
  depth: number;
  childCount: number;
  expanded: boolean;
  isOrphan: boolean;
  hasCycle: boolean;
  path: string[];
}

export interface TreeBuildResult<T extends Record<string, unknown> = Record<string, unknown>> {
  mode: "tree" | "flat";
  parentField?: string;
  primaryKeyField: string;
  roots: TreeNode<T>[];
  nodeMap: Record<string, TreeNode<T>>;
  orphans: string[];
  cycles: string[];
  diagnostics: DiagnosticItem[];
}

export function detectParentField(
  fields: readonly string[],
  explicitPrimaryKey?: string,
): TreeDetectionResult {
  const lowerToOriginal = new Map<string, string>();
  for (const field of fields) {
    const lower = field.trim().toLowerCase();
    if (lower && !lowerToOriginal.has(lower)) {
      lowerToOriginal.set(lower, field);
    }
  }

  let primaryKeyField = explicitPrimaryKey ?? "";
  if (!primaryKeyField) {
    for (const candidate of PRIMARY_KEY_CANDIDATES) {
      const match = lowerToOriginal.get(candidate);
      if (match) {
        primaryKeyField = match;
        break;
      }
    }
  }
  if (!primaryKeyField) {
    primaryKeyField = fields[0] ?? "id";
  }

  for (const candidate of PARENT_FIELD_PRIORITY) {
    const match = lowerToOriginal.get(candidate);
    if (match) {
      return {
        detected: true,
        parentField: match,
        primaryKeyField,
      };
    }
  }

  return {
    detected: false,
    primaryKeyField,
  };
}

function toKeyString(value: unknown): string | null {
  if (value === null || value === undefined) return null;
  const text = String(value).trim();
  return text === "" ? null : text;
}

export function buildSelfReferentialTree<T extends Record<string, unknown>>(
  records: readonly T[],
  options: {
    fields?: readonly string[];
    primaryKeyField?: string;
    defaultExpanded?: boolean;
    sourceFile?: string;
  } = {},
): TreeBuildResult<T> {
  const sampleFields =
    options.fields && options.fields.length > 0
      ? options.fields
      : records.length > 0
        ? Object.keys(records[0])
        : [];

  const detection = detectParentField(sampleFields, options.primaryKeyField);
  if (!detection.detected || !detection.parentField) {
    const flatNodes: TreeNode<T>[] = records.map((record, index) => {
      const id = toKeyString(record[detection.primaryKeyField]) ?? String(index);
      return {
        id,
        parentId: null,
        record,
        children: [],
        depth: 0,
        childCount: 0,
        expanded: false,
        isOrphan: false,
        hasCycle: false,
        path: [id],
      };
    });
    const nodeMap: Record<string, TreeNode<T>> = {};
    for (const node of flatNodes) nodeMap[node.id] = node;
    return {
      mode: "flat",
      primaryKeyField: detection.primaryKeyField,
      roots: flatNodes,
      nodeMap,
      orphans: [],
      cycles: [],
      diagnostics: [],
    };
  }

  const parentField = detection.parentField;
  const pkField = detection.primaryKeyField;
  const defaultExpanded = options.defaultExpanded ?? false;
  const sourceFile = options.sourceFile ?? "data.db";

  const nodeMap: Record<string, TreeNode<T>> = {};
  const orderedIds: string[] = [];

  for (let i = 0; i < records.length; i++) {
    const record = records[i];
    const id = toKeyString(record[pkField]) ?? String(i);
    const parentId = toKeyString(record[parentField]);
    nodeMap[id] = {
      id,
      parentId,
      record,
      children: [],
      depth: 0,
      childCount: 0,
      expanded: defaultExpanded,
      isOrphan: false,
      hasCycle: false,
      path: [id],
    };
    orderedIds.push(id);
  }

  const roots: TreeNode<T>[] = [];
  const orphans: string[] = [];
  const cycles: string[] = [];
  const diagnostics: DiagnosticItem[] = [];

  const createsCycle = (nodeId: string, candidateParentId: string): boolean => {
    if (nodeId === candidateParentId) return true;
    const visited = new Set<string>([nodeId]);
    let cursor: string | null = candidateParentId;
    while (cursor) {
      if (visited.has(cursor)) return true;
      visited.add(cursor);
      cursor = nodeMap[cursor]?.parentId ?? null;
    }
    return false;
  };

  for (const id of orderedIds) {
    const node = nodeMap[id];
    if (!node.parentId) {
      roots.push(node);
      continue;
    }
    const parent = nodeMap[node.parentId];
    if (!parent) {
      node.isOrphan = true;
      orphans.push(id);
      roots.push(node);
      diagnostics.push(
        createLogicDiagnostic(
          "LGC-TREE-ORPHAN",
          "warning",
          "logic",
          sourceFile,
          0,
          0,
          `Orphan record ${id} references missing parent ${node.parentId}`,
          `السجل ${id} يشير إلى أب غير موجود (${node.parentId}).`,
          "راجع قيمة حقل الأب أو أنشئ السجل الأب المفقود.",
          "تحقق من قيمة حقل الأب في السجل واربطه بأب صالح أو اجعله جذراً.",
          "أعد بناء الشجرة وتأكد من اختفاء شارة اليتيم.",
        ),
      );
      continue;
    }
    if (createsCycle(id, node.parentId)) {
      node.hasCycle = true;
      cycles.push(id);
      roots.push(node);
      diagnostics.push(
        createLogicDiagnostic(
          "LGC-TREE-CYCLE",
          "error",
          "logic",
          sourceFile,
          0,
          0,
          `Cycle detected for record ${id} with parent ${node.parentId}`,
          `تم اكتشاف حلقة دائرية في السجل ${id} مع الأب ${node.parentId}.`,
          "امنع إسناد السجل لنفسه أو لأحد أحفاده.",
          "عدّل حقل الأب للسجل بحيث يشير إلى عقدة أعلى خارج مساره الفرعي.",
          "نفّذ التحقق الشجري وتأكد من اختفاء شارة الحلقة.",
        ),
      );
      continue;
    }
    parent.children.push(node);
  }

  const computeMeta = (node: TreeNode<T>, depth: number, ancestorPath: string[]) => {
    node.depth = depth;
    node.path = [...ancestorPath, node.id];
    node.childCount = node.children.length;
    for (const child of node.children) {
      computeMeta(child, depth + 1, node.path);
    }
  };

  for (const root of roots) {
    computeMeta(root, 0, []);
  }

  return {
    mode: "tree",
    parentField,
    primaryKeyField: pkField,
    roots,
    nodeMap,
    orphans,
    cycles,
    diagnostics,
  };
}

export function canReparentNode<T extends Record<string, unknown>>(
  nodeMap: Record<string, TreeNode<T>>,
  nodeId: string,
  newParentId: string | null,
): boolean {
  if (!newParentId) return true;
  if (nodeId === newParentId) return false;
  const target = nodeMap[newParentId];
  if (!target) return false;
  return !target.path.includes(nodeId);
}

export function filterTreeWithAncestors<T extends Record<string, unknown>>(
  roots: readonly TreeNode<T>[],
  query: string,
): TreeNode<T>[] {
  const normalizedQuery = query.trim().toLowerCase();
  if (!normalizedQuery) return [...roots];

  const matchRecord = (node: TreeNode<T>): boolean =>
    node.id.toLowerCase().includes(normalizedQuery) ||
    Object.values(node.record).some(
      (val) => val !== null && val !== undefined && String(val).toLowerCase().includes(normalizedQuery),
    );

  const filterNode = (node: TreeNode<T>): TreeNode<T> | null => {
    const filteredChildren = node.children
      .map(filterNode)
      .filter((child): child is TreeNode<T> => child !== null);

    if (matchRecord(node) || filteredChildren.length > 0) {
      return {
        ...node,
        children: filteredChildren,
        childCount: filteredChildren.length,
        expanded: filteredChildren.length > 0 ? true : node.expanded,
      };
    }
    return null;
  };

  return roots
    .map(filterNode)
    .filter((node): node is TreeNode<T> => node !== null);
}

export function setAllNodesExpanded<T extends Record<string, unknown>>(
  roots: readonly TreeNode<T>[],
  expanded: boolean,
): void {
  for (const node of roots) {
    node.expanded = expanded;
    setAllNodesExpanded(node.children, expanded);
  }
}

export function toUisdkTreeGridSpec<T extends Record<string, unknown>>(
  tree: TreeBuildResult<T>,
  overrides: Partial<TreeGridSpec> = {},
): TreeGridSpec {
  const expandedIds = Object.values(tree.nodeMap)
    .filter((node) => node.expanded)
    .map((node) => node.id);

  return createDefaultTreeGridSpec({
    treeData: tree.roots,
    parentKey: tree.parentField,
    primaryKey: tree.primaryKeyField,
    expandedIds,
    orphanIds: tree.orphans,
    cycleIds: tree.cycles,
    showConnectors: true,
    ...overrides,
  });
}
