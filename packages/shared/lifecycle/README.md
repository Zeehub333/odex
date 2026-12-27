# الغرض
تعريف عقد دورة حياة الحزمة ورسم روابط التطبيقات والمساحات والكيانات.

# المدخلات / المخرجات المتوقعة
- المدخلات: manifest الحزمة، entityKeys، dbRef، workspace folders وapp bindings.
- المخرجات: SystemLifecycleGraph وPackageLinkageManifest وحالات تحقق.

# الحدود والممنوعات
- لا ينفذ SQL أو يملأ واجهات العرض.
- لا يكرر core/osm أو catalog التشخيصات.
- لا يحدد خصائص نوع تقرير أو مستند منفردة.

# علاقة CLI / OSM
- OSM يوفر الحزمة والسجل، بينما shell/runtime يطبق Routing والتشغيل والتدقيق.
