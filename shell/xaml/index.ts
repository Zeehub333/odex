import { introspectContracts, type ComponentManifest } from "./reflection/contract_introspector";
import { guardContract } from "./guards/contract_guard";
import { emitXaml, type XamlEmitResult } from "./compiler/xaml_emitter";
import { renderJinja, type JinjaRenderResult } from "./jinja/jinja_engine";
import { TemplateCache } from "./jinja/template_cache";
import { watchSDKComponents, type SDKWatcherHandle } from "./watcher/sdk_watcher";

export {
  buildXamlEntityContext,
  exportEntityBindingMap,
  resolveEntityXamlBindings,
  routeEntityDefinitionIssues,
} from "./entity_binding_map";
export type { EntityBindingMap, EntityFieldBinding } from "./entity_binding_map";
export { DiagnosticRouter, createNetworkDiagnostic } from "../runtime/diagnostic_router";
export type {
  DiagnosticRouteContext,
  DiagnosticHistoryEntry,
} from "../runtime/diagnostic_router";
export { translateDiagnosticRouteBinding } from "./translators/binding_translator";
export {
  buildRexUrl,
  parseRexUrl,
  replaceRexUrlParams,
  replaceRexUrlState,
  buildFolderDrivenAppUrl,
  buildFolderDrivenWorkspaceUrl,
} from "../runtime/url_template";
export {
  detectDeviceLanguage,
  setLanguageOverride,
  getDirectionForLang,
  getPluralIndex,
  parsePMDictionary,
  normalizeIdentifierFallback,
  getMissingLocalizationKeys,
  clearMissingLocalizationKeys,
  createTranslator,
  createPluralTranslator,
  loadLocalizationBundle,
  applyDocumentLocalization,
} from "../runtime/localize";
export type { Direction, LocalizationBundle, TranslatorOptions } from "../runtime/localize";
export {
  PARENT_FIELD_PRIORITY,
  detectParentField,
  buildSelfReferentialTree,
  canReparentNode,
  filterTreeWithAncestors,
  setAllNodesExpanded,
  toUisdkTreeGridSpec,
} from "../runtime/tree_mode";
export type {
  TreeDetectionResult,
  TreeNode,
  TreeBuildResult,
} from "../runtime/tree_mode";

export type XamlEngineResult = XamlEmitResult & {
  guardValid: boolean;
  diagnostics: string[];
};

export class XamlEngine {
  private manifest: ComponentManifest = {};
  private cache = new TemplateCache();
  private watcher?: SDKWatcherHandle;

  public constructor(componentsPath?: string) {
    this.refreshManifest();
    if (componentsPath) {
      this.watcher = watchSDKComponents(componentsPath, () => this.refreshManifest());
    }
  }

  public refreshManifest(): ComponentManifest {
    this.manifest = introspectContracts();
    this.cache.invalidateAll();
    return this.manifest;
  }

  public stopWatch(): void {
    this.watcher?.stop();
  }

  public resolveComponent(name: string) {
    return this.manifest[name];
  }

  public emitXaml(contract: Record<string, unknown>, context: Record<string, unknown> = {}, name?: string): XamlEngineResult {
    const resolvedName = name ?? String(contract.kind ?? "Component");
    const entry = this.resolveComponent(resolvedName);
    if (!entry) {
      return {
        xaml: "",
        attributes: {},
        guardValid: false,
        diagnostics: [`UI-E001: Component ${resolvedName} is not present in UISDK manifest`],
      };
    }

    const guard = guardContract(entry, contract);
    if (!guard.valid) {
      return {
        xaml: "",
        attributes: {},
        guardValid: false,
        diagnostics: [`${guard.code}: ${guard.message}`],
      };
    }

    const renderedContract: Record<string, unknown> = {};
    for (const [key, value] of Object.entries(contract)) {
      if (typeof value === "string") {
        const result = renderJinja(value, context);
        renderedContract[key] = result.output;
      } else {
        renderedContract[key] = value;
      }
    }

    const emitted = emitXaml(resolvedName, renderedContract);
    return { ...emitted, guardValid: true, diagnostics: [] };
  }

  public renderTemplate(template: string, context: Record<string, unknown> = {}): JinjaRenderResult {
    const key = `${template.length}:${template}`;
    const cached = this.cache.get(key);
    if (cached?.rendered) {
      return { output: cached.rendered, warnings: [] };
    }
    const rendered = renderJinja(template, context);
    this.cache.set(key, { source: template, rendered: rendered.output });
    return rendered;
  }
}
