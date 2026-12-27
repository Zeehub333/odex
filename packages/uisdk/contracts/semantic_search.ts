export type SemanticSearchMode = "keyword" | "semantic" | "hybrid" | "fuzzy";

export interface SemanticSearchContract {
  enabled: boolean;
  mode: SemanticSearchMode;
  threshold: number;
  synonyms: string[];
  queryExpansion: boolean;
  highlightMatches: boolean;
  rankByRelevance: boolean;
  rtlNormalize: boolean;
  preserveAncestors: boolean;
  matchDimensionsAndMeasures: boolean;
  engineRef: string;
  intentHints: string[];
  recentQueries: string[];
  suggestionsLimit: number;
  debounceMs: number;
}

export function createDefaultSemanticSearch(overrides: Partial<SemanticSearchContract> = {}): SemanticSearchContract {
  return {
    enabled: false,
    mode: "hybrid",
    threshold: 0.55,
    synonyms: [],
    queryExpansion: true,
    highlightMatches: true,
    rankByRelevance: true,
    rtlNormalize: true,
    preserveAncestors: true,
    matchDimensionsAndMeasures: true,
    engineRef: "core.engines.search",
    intentHints: [],
    recentQueries: [],
    suggestionsLimit: 8,
    debounceMs: 250,
    ...overrides,
  };
}

export interface SemanticSearchValidationResult {
  valid: boolean;
  errors: string[];
}

export function validateSemanticSearch(contract: Partial<SemanticSearchContract>): SemanticSearchValidationResult {
  const errors: string[] = [];
  if (contract.threshold !== undefined && (contract.threshold < 0 || contract.threshold > 1)) {
    errors.push("threshold must be between 0 and 1");
  }
  if (contract.suggestionsLimit !== undefined && contract.suggestionsLimit < 0) {
    errors.push("suggestionsLimit cannot be negative");
  }
  if (contract.debounceMs !== undefined && contract.debounceMs < 0) {
    errors.push("debounceMs cannot be negative");
  }
  if (contract.mode && !["keyword", "semantic", "hybrid", "fuzzy"].includes(contract.mode)) {
    errors.push("mode is not supported");
  }
  return { valid: errors.length === 0, errors };
}
