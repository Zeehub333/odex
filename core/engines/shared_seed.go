package engines

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

var sharedCountries = []struct {
	Code string
	Name string
}{
	{"AD", "أندورا"}, {"AE", "الإمارات العربية المتحدة"}, {"AF", "أفغانستان"}, {"AG", "أنتيغوا وباربودا"}, {"AL", "ألبانيا"}, {"AM", "أرمينيا"}, {"AO", "أنغولا"}, {"AR", "الأرجنتين"}, {"AT", "النمسا"}, {"AU", "أستراليا"},
	{"AZ", "أذربيجان"}, {"BA", "البوسنة والهرسك"}, {"BB", "باربادوس"}, {"BD", "بنغلاديش"}, {"BE", "بلجيكا"}, {"BF", "بوركينا فاسو"}, {"BG", "بلغاريا"}, {"BH", "البحرين"}, {"BI", "بوروندي"}, {"BJ", "بنين"},
	{"BN", "بروناي"}, {"BO", "بوليفيا"}, {"BR", "البرازيل"}, {"BS", "البهاما"}, {"BT", "بوتان"}, {"BW", "بوتسوانا"}, {"BY", "بيلاروس"}, {"BZ", "بليز"}, {"CA", "كندا"}, {"CD", "الكونغو الديمقراطية"},
	{"CF", "جمهورية إفريقيا الوسطى"}, {"CG", "الكونغو"}, {"CH", "سويسرا"}, {"CI", "ساحل العاج"}, {"CL", "تشيلي"}, {"CM", "الكاميرون"}, {"CN", "الصين"}, {"CO", "كولومبيا"}, {"CR", "كوستاريكا"}, {"CU", "كوبا"},
	{"CV", "الرأس الأخضر"}, {"CY", "قبرص"}, {"CZ", "التشيك"}, {"DE", "ألمانيا"}, {"DJ", "جيبوتي"}, {"DK", "الدنمارك"}, {"DM", "دومينيكا"}, {"DO", "الدومينيكان"}, {"DZ", "الجزائر"}, {"EC", "الإكوادور"},
	{"EE", "إستونيا"}, {"EG", "مصر"}, {"ER", "إريتريا"}, {"ES", "إسبانيا"}, {"ET", "إثيوبيا"}, {"FI", "فنلندا"}, {"FJ", "فيجي"}, {"FM", "ميكرونيزيا"}, {"FR", "فرنسا"}, {"GA", "الغابون"},
	{"GB", "المملكة المتحدة"}, {"GD", "غرينادا"}, {"GE", "جورجيا"}, {"GH", "غانا"}, {"GM", "غامبيا"}, {"GN", "غينيا"}, {"GQ", "غينيا الاستوائية"}, {"GR", "اليونان"}, {"GT", "غواتيمالا"}, {"GW", "غينيا بيساو"},
	{"GY", "غيانا"}, {"HN", "هندوراس"}, {"HR", "كرواتيا"}, {"HT", "هايتي"}, {"HU", "المجر"}, {"ID", "إندونيسيا"}, {"IE", "أيرلندا"}, {"IL", "إسرائيل"}, {"IN", "الهند"}, {"IQ", "العراق"},
	{"IR", "إيران"}, {"IS", "آيسلندا"}, {"IT", "إيطاليا"}, {"JM", "جامايكا"}, {"JO", "الأردن"}, {"JP", "اليابان"}, {"KE", "كينيا"}, {"KG", "قيرغيزستان"}, {"KH", "كمبوديا"}, {"KI", "كيريباس"},
	{"KM", "جزر القمر"}, {"KN", "سانت كيتس ونيفيس"}, {"KP", "كوريا الشمالية"}, {"KR", "كوريا الجنوبية"}, {"KW", "الكويت"}, {"KZ", "كازاخستان"}, {"LA", "لاوس"}, {"LB", "لبنان"}, {"LC", "سانت لوسيا"}, {"LI", "ليختنشتاين"},
	{"LK", "سريلانكا"}, {"LR", "ليبيريا"}, {"LS", "ليسوتو"}, {"LT", "ليتوانيا"}, {"LU", "لوكسمبورغ"}, {"LV", "لاتفيا"}, {"LY", "ليبيا"}, {"MA", "المغرب"}, {"MC", "موناكو"}, {"MD", "مولدوفا"},
	{"ME", "الجبل الأسود"}, {"MG", "مدغشقر"}, {"MH", "جزر مارشال"}, {"MK", "مقدونيا الشمالية"}, {"ML", "مالي"}, {"MM", "ميانمار"}, {"MN", "منغوليا"}, {"MR", "موريتانيا"}, {"MT", "مالطا"}, {"MU", "موريشيوس"},
	{"MV", "المالديف"}, {"MW", "ملاوي"}, {"MX", "المكسيك"}, {"MY", "ماليزيا"}, {"MZ", "موزمبيق"}, {"NA", "ناميبيا"}, {"NE", "النيجر"}, {"NG", "نيجيريا"}, {"NI", "نيكاراغوا"}, {"NL", "هولندا"},
	{"NO", "النرويج"}, {"NP", "نيبال"}, {"NR", "ناورو"}, {"NZ", "نيوزيلندا"}, {"OM", "عُمان"}, {"PA", "بنما"}, {"PE", "بيرو"}, {"PG", "بابوا غينيا الجديدة"}, {"PH", "الفلبين"}, {"PK", "باكستان"},
	{"PL", "بولندا"}, {"PT", "البرتغال"}, {"PY", "باراغواي"}, {"QA", "قطر"}, {"RO", "رومانيا"}, {"RS", "صربيا"}, {"RU", "روسيا"}, {"RW", "رواندا"}, {"SA", "السعودية"}, {"SB", "جزر سليمان"},
	{"SC", "سيشل"}, {"SD", "السودان"}, {"SE", "السويد"}, {"SG", "سنغافورة"}, {"SI", "سلوفينيا"}, {"SK", "سلوفاكيا"}, {"SL", "سيراليون"}, {"SN", "السنغال"}, {"SO", "الصومال"}, {"SR", "سورينام"},
	{"SS", "جنوب السودان"}, {"ST", "ساو تومي وبرينسيب"}, {"SV", "السلفادور"}, {"SY", "سوريا"}, {"SZ", "إسواتيني"}, {"TD", "تشاد"}, {"TG", "توغو"}, {"TH", "تايلاند"}, {"TJ", "طاجيكستان"}, {"TL", "تيمور الشرقية"},
	{"TM", "تركمانستان"}, {"TN", "تونس"}, {"TO", "تونغا"}, {"TR", "تركيا"}, {"TT", "ترينيداد وتوباغو"}, {"TV", "توفالو"}, {"TZ", "تنزانيا"}, {"UA", "أوكرانيا"}, {"UG", "أوغندا"}, {"US", "الولايات المتحدة"},
	{"UY", "الأوروغواي"}, {"UZ", "أوزبكستان"}, {"VA", "الفاتيكان"}, {"VC", "سانت فينسنت والغرينادين"}, {"VE", "فنزويلا"}, {"VN", "فيتنام"}, {"VU", "فانواتو"}, {"WS", "ساموا"}, {"YE", "اليمن"}, {"ZA", "جنوب إفريقيا"},
	{"ZM", "زامبيا"}, {"ZW", "زيمبابوي"},
}

var sharedCurrencies = []struct {
	Code   string
	Name   string
	Symbol string
}{
	{"AED", "درهم إماراتي", "د.إ"}, {"AFN", "أفغاني", "؋"}, {"ALL", "ليك", "L"}, {"AMD", "درام", "֏"}, {"ANG", "غيلدر", "ƒ"}, {"AOA", "كوانزا", "Kz"}, {"ARS", "بيزو أرجنتيني", "$"}, {"AUD", "دولار أسترالي", "A$"}, {"AWG", "فلورن أروبا", "ƒ"}, {"AZN", "مانات", "₼"},
	{"BAM", "مارك", "KM"}, {"BBD", "دولار بربادوسي", "$"}, {"BDT", "تاكا", "৳"}, {"BGN", "ليف", "лв"}, {"BHD", "دينار بحريني", "د.ب"}, {"BIF", "فرنك بروندي", "Fr"}, {"BND", "دولار بروناي", "$"}, {"BOB", "بوليفيانو", "Bs"}, {"BRL", "ريال برازيلي", "R$"}, {"BSD", "دولار بهامي", "$"},
	{"BTN", "نولتروم", "Nu"}, {"BWP", "بولا", "P"}, {"BYN", "روبل بيلاروسي", "Br"}, {"BZD", "دولار بليزي", "$"}, {"CAD", "دولار كندي", "C$"}, {"CDF", "فرنك كونغولي", "FC"}, {"CHF", "فرنك سويسري", "CHF"}, {"CLP", "بيزو تشيلي", "$"}, {"CNY", "يوان", "¥"}, {"COP", "بيزو كولومبي", "$"},
	{"CRC", "كولون", "₡"}, {"CUP", "بيزو كوبي", "$"}, {"CVE", "اسكودو", "$"}, {"CZK", "كورونا", "Kč"}, {"DJF", "فرنك جيبوتي", "Fdj"}, {"DKK", "كرونة", "kr"}, {"DOP", "بيزو دومينيكاني", "$"}, {"DZD", "دينار جزائري", "د.ج"}, {"EGP", "جنيه مصري", "ج.م"}, {"ERN", "ناكفا", "Nfk"},
	{"ETB", "بر", "Br"}, {"EUR", "يورو", "€"}, {"FJD", "دولار فيجي", "$"}, {"GBP", "جنيه إسترليني", "£"}, {"GEL", "لارى", "₾"}, {"GHS", "سيدي", "₵"}, {"GMD", "دالاسي", "D"}, {"GNF", "فرنك غيني", "Fr"}, {"GTQ", "كتزال", "Q"}, {"GYD", "دولار غياني", "$"},
	{"HKD", "دولار هونغ كونغ", "HK$"}, {"HNL", "ليمبيرا", "L"}, {"HRK", "كونا", "kn"}, {"HTG", "غورد", "G"}, {"HUF", "فورنت", "Ft"}, {"IDR", "روبية", "Rp"}, {"ILS", "شيكل", "₪"}, {"INR", "روبية هندية", "₹"}, {"IQD", "دينار عراقي", "د.ع"}, {"IRR", "ريال إيراني", "﷼"},
	{"ISK", "كرونا", "kr"}, {"JMD", "دولار جامايكي", "J$"}, {"JOD", "دينار أردني", "د.ا"}, {"JPY", "ين", "¥"}, {"KES", "شلن كيني", "Sh"}, {"KGS", "سوم", "сом"}, {"KHR", "ريال", "៛"}, {"KMF", "فرنك قمري", "Fr"}, {"KPW", "وون شمالي", "₩"}, {"KRW", "وون جنوبى", "₩"},
	{"KWD", "دينار كويتي", "د.ك"}, {"KZT", "تنغه", "₸"}, {"LAK", "كيب", "₭"}, {"LBP", "ليرة لبنانية", "ل.ل"}, {"LKR", "روبية سريلانكية", "Rs"}, {"LRD", "دولار ليبيري", "$"}, {"LSL", "لوتي", "L"}, {"LYD", "دينار ليبي", "د.ل"}, {"MAD", "درهم مغربي", "د.م"}, {"MDL", "ليو", "L"},
	{"MGA", "أرياري", "Ar"}, {"MKD", "دينار مقدوني", "ден"}, {"MMK", "كيات", "K"}, {"MNT", "توغريك", "₮"}, {"MOP", "باتاكا", "MOP$"}, {"MRU", "أوقية", "UM"}, {"MUR", "روبية موريشية", "₨"}, {"MVR", "روفيه", "Rf"}, {"MWK", "كواشا", "MK"}, {"MXN", "بيزو مكسيكي", "$"},
	{"MYR", "رينغيت", "RM"}, {"MZN", "متكال", "MT"}, {"NAD", "دولار ناميبي", "$"}, {"NGN", "نايرا", "₦"}, {"NIO", "كوردوبا", "C$"}, {"NOK", "كرونة نرويجية", "kr"}, {"NPR", "روبية نيبالية", "₨"}, {"NZD", "دولار نيوزيلندي", "NZ$"}, {"OMR", "ريال عماني", "ر.ع"}, {"PAB", "بالبوا", "B/."},
	{"PEN", "سول", "S/"}, {"PGK", "كينا", "K"}, {"PHP", "بيزو فلبيني", "₱"}, {"PKR", "روبية باكستانية", "₨"}, {"PLN", "زلوتي", "zł"}, {"PYG", "غواراني", "₲"}, {"QAR", "ريال قطري", "ر.ق"}, {"RON", "ليو روماني", "lei"}, {"RSD", "دينار صربي", "дин"}, {"RUB", "روبل", "₽"},
	{"RWF", "فرنك رواندي", "Fr"}, {"SAR", "ريال سعودي", "ر.س"}, {"SBD", "دولار جزر سليمان", "$"}, {"SCR", "روبية سيشيلية", "₨"}, {"SDG", "جنيه سوداني", "ج.س"}, {"SEK", "كرونة سويدية", "kr"}, {"SGD", "دولار سنغافوري", "S$"}, {"SHP", "جنيه سانت هيلانة", "£"}, {"SLL", "ليون", "Le"}, {"SOS", "شلن صومالي", "Sh"},
	{"SRD", "دولار سورينامي", "$"}, {"SSP", "جنيه جنوب سوداني", "£"}, {"STN", "دوبرا", "Db"}, {"SVC", "كولون", "$"}, {"SYP", "ليرة سورية", "ل.س"}, {"SZL", "ليلانجيني", "L"}, {"THB", "بات", "฿"}, {"TJS", "سوموني", "SM"}, {"TMT", "مانات تركمانستاني", "m"}, {"TND", "دينار تونسي", "د.ت"},
	{"TOP", "بانغا", "T$"}, {"TRY", "ليرة تركية", "₺"}, {"TTD", "دولار ترينيداد", "TT$"}, {"TWD", "دولار تايواني", "NT$"}, {"TZS", "شلن تنزاني", "Sh"}, {"UAH", "هريفنيا", "₴"}, {"UGX", "شلن أوغندي", "Sh"}, {"USD", "دولار أمريكي", "$"}, {"UYU", "بيزو أوروغواياني", "$"}, {"UZS", "سوم", "лв"},
	{"VES", "بوليفار", "Bs"}, {"VND", "دونغ", "₫"}, {"VUV", "فاتو", "Vt"}, {"WST", "تالا", "T"}, {"XAF", "فرنك وسط إفريقي", "Fr"}, {"XCD", "دولار شرق الكاريبي", "$"}, {"XOF", "فرنك غرب إفريقي", "Fr"}, {"XPF", "فرنك المحيط", "₣"}, {"YER", "ريال يمني", "ر.ي"}, {"ZAR", "راند", "R"},
	{"ZMW", "كواشا زامبي", "ZK"}, {"ZWL", "دولار زيمبابوي", "$"},
}

func SeedSharedData(packageRoot string) (map[string]int, error) {
	dataDir := filepath.Join(packageRoot, "data")
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", filepath.Join(dataDir, "odex.db"))
	if err != nil {
		return nil, err
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		return nil, err
	}
	tx, err := db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	for _, schema := range []string{
		`CREATE TABLE IF NOT EXISTS countries (id INTEGER PRIMARY KEY, code TEXT UNIQUE NOT NULL, name_ar TEXT NOT NULL, name_en TEXT NOT NULL DEFAULT '', active INTEGER NOT NULL DEFAULT 1)`,
		`CREATE TABLE IF NOT EXISTS currencies (id INTEGER PRIMARY KEY, code TEXT UNIQUE NOT NULL, name_ar TEXT NOT NULL, symbol TEXT NOT NULL DEFAULT '', precision INTEGER NOT NULL DEFAULT 2, active INTEGER NOT NULL DEFAULT 1)`,
		`CREATE TABLE IF NOT EXISTS cities (id INTEGER PRIMARY KEY, country_id INTEGER NOT NULL, code TEXT NOT NULL, name_ar TEXT NOT NULL, name_en TEXT NOT NULL DEFAULT '', active INTEGER NOT NULL DEFAULT 1, UNIQUE(country_id, code))`,
	} {
		if _, err := tx.Exec(schema); err != nil {
			return nil, err
		}
	}
	countryCount := 0
	countryIDs := map[string]int{}
	for i, country := range sharedCountries {
		if i >= 100 {
			break
		}
		id := i + 1
		result, err := tx.Exec(`INSERT INTO countries(id,code,name_ar,name_en,active) VALUES(?,?,?, '',1)
			ON CONFLICT(id) DO UPDATE SET code=excluded.code,name_ar=excluded.name_ar,active=1`, id, country.Code, country.Name)
		if err != nil {
			return nil, err
		}
		if rows, _ := result.RowsAffected(); rows > 0 {
			countryCount += int(rows)
		}
		countryIDs[country.Code] = id
	}
	currencyCount := 0
	for i, currency := range sharedCurrencies {
		if i >= 100 {
			break
		}
		result, err := tx.Exec(`INSERT INTO currencies(id,code,name_ar,symbol,precision,active) VALUES(?,?,?,?,2,1)
			ON CONFLICT(code) DO UPDATE SET name_ar=excluded.name_ar,symbol=excluded.symbol,active=1`,
			i+1, currency.Code, currency.Name, currency.Symbol)
		if err != nil {
			return nil, err
		}
		if rows, _ := result.RowsAffected(); rows > 0 {
			currencyCount += int(rows)
		}
	}
	cityCount := 0
	for _, country := range sharedCountries {
		if countryIDs[country.Code] == 0 {
			continue
		}
		for cityIndex := 1; cityIndex <= 10; cityIndex++ {
			code := fmt.Sprintf("%s-C%02d", country.Code, cityIndex)
			name := fmt.Sprintf("مدينة %02d - %s", cityIndex, country.Name)
			result, err := tx.Exec(`INSERT INTO cities(country_id,code,name_ar,active) VALUES(?,?,?,1)
				ON CONFLICT(country_id,code) DO UPDATE SET name_ar=excluded.name_ar,active=1`,
				countryIDs[country.Code], code, name)
			if err != nil {
				return nil, err
			}
			if rows, _ := result.RowsAffected(); rows > 0 {
				cityCount += int(rows)
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return map[string]int{"countries": countryCount, "currencies": currencyCount, "cities": cityCount}, nil
}
