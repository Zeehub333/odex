# الغرض
تجميع المعمارية العليا للنظام مع فصل الخلفية والواجهة والحزم والإطار ومخرجات العمل.

# المدخلات / المخرجات المتوقعة
- المدخلات: شجرة مصادر وصلاحيات المعمارية وتعريفات العمل المعتمدة.
- المخرجات: بنية مجلدات موثقة، وسجلات CLI، ومخرجات تعريفية فقط.

# الحدود والممنوعات
- لا يحتوي كود تنفيذي ضمن الشجرة المعمارية.
- لا يسمح بتبعيات دائرية بين core وshell وpackages وframework وworkspaces.
- لا يعدل المجلدات خارج الهيكل المعتمد دون ملاحظة معمارية.

# علاقة CLI / OSM
- OSM يدير الحزم والتطبيقات والتقارير والنماذج ويقرر مواقعها المعتمدة.

# Git scripts
- Windows:
  - `_scripts\git-clone.bat [repo-url] [target-dir]`
  - `_scripts\git-pull.bat`
  - `_scripts\git-push.bat "commit message"`
- Linux / macOS:
  - `_scripts/git-clone.sh [repo-url] [target-dir]`
  - `_scripts/git-pull.sh`
  - `_scripts/git-push.sh "commit message"`

المستودع الافتراضي:
`https://github.com/Zeehub333/odex.git`

# Setup
- Windows: `_scripts\setup.bat`
- Windows PowerShell: `powershell -ExecutionPolicy Bypass -File _scripts\setup.ps1`
- Linux / macOS: `_scripts/setup.sh`

يتحقق الإعداد أولاً من `go` و`node` و`npm`. إذا غاب أحدها، يحاول Setup تثبيته عبر
Winget على Windows أو مدير الحزم المناسب على Linux/macOS.

# Windows setup executable
- أنشئ الملف: `_scripts\build-osm-setup.bat`
- النسخة النهائية: `_scripts\osm-setup.exe`

# Inno Setup installer
- ملف الميثاق: `_scripts\osm-setup.iss`
- سكربت البناء: `_scripts\build-osm-inno.bat`
- المثبت الناتج: `_scripts\dist\osm-setup.exe`
- المثبت في الجذر: `osm-inno-setup.exe`

# OSM window
- نافذة خدمة Windows: `_scripts\osm-window.exe`
- سكربت البناء: `_scripts\build-osm-window.bat`
