# الغرض
تسجيل مصدر تعريفات قواعد قواعد البيانات داخل core/osm كمرجع وحيد.

# المدخلات / المخرجات المتوقعة
- المدخلات: rule key وdefinition وchecksum وإصداره.
- المخرجات: مواصفات قواعد جاهزة لنسخها إلى data.db.

# الحدود والممنوعات
- لا تُنسخ قاعدة rule إلى التطبيق أو workspace.
- لا يتجاهل Migrator checksum أو drift.

# علاقة CLI / OSM
- connections.json يحدد ruleKeys المفعلة؛ OSM يقرأها ويصدرها للمigrator.
