# الغرض
المستودع الوحيد لمساحات عمل حزمة REX، ومنظم حسب workspace ثم نوع المورد.

# المدخلات / المخرجات المتوقعة
- المدخلات: سجلات وبيانات وتقارير ومستندات قابلة للطباعة.
- المخرجات:
  - `vouchers/`
  - `transfers/`
  - `customers/`

لكل مساحة عمل:

```text
<workspace>/
├── records/
├── reports/
├── docs/
└── printible/
```

# الحدود والممنوعات
- لا توجد workspaces خارج `packages/rex/workspaces/`.
- لا يسمح بإضافة نوع مورد خارج `records`, `reports`, `docs`, `printible`.
- لا يحتوي كود واجهة، كود تنفيذي، أو سجل تشخيص مستقل.
- لا تعاد كتابة مسارات المساحة في Manifest أو URL يدويًا.

# علاقة CLI / OSM
- أسماء الحزمة والمساحة ونوع المورد مشتقة من مجلدات workspaces.
- الحفظ والتحقق والتحديث تمر عبر `core/osm`.
- مسارات المورد تنظم بالصيغة:

```text
<package>/<workspace>/<resource-kind>/<resource-id-or-subpath>?<query-only-params>
```
