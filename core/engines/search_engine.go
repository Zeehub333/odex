package engines

// Search engine contract: deterministic query stack, ranking orchestration,
// Record/Report hit ordering, and index fallback policy.
// Pipeline: normalize -> tokenize/expand -> search index -> apply filters ->
// rank by BM25/exact/field priority -> return Unified Hits.
