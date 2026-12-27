export type TemplateCacheEntry = {
  source: string;
  rendered: string;
  revision: number;
};

export class TemplateCache {
  private entries = new Map<string, TemplateCacheEntry>();
  private revision = 0;

  public invalidateAll(): number {
    this.entries.clear();
    this.revision += 1;
    return this.revision;
  }

  public get(key: string): TemplateCacheEntry | undefined {
    return this.entries.get(key);
  }

  public set(key: string, entry: Omit<TemplateCacheEntry, "revision">): TemplateCacheEntry {
    const cached = { ...entry, revision: this.revision };
    this.entries.set(key, cached);
    return cached;
  }
}
