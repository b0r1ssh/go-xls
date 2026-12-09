package xls

// The names of the months and days of each language and its long date and
// time, as Windows gives them.

var (
	namesArabic = dateNames{
		months:     [12]string{"يناير", "فبراير", "مارس", "ابريل", "مايو", "يونيو", "يوليو", "اغسطس", "سبتمبر", "اكتوبر", "نوفمبر", "ديسمبر"},
		abbrMonths: [12]string{"يناير", "فبراير", "مارس", "ابريل", "مايو", "يونيو", "يوليو", "اغسطس", "سبتمبر", "اكتوبر", "نوفمبر", "ديسمبر"},
		days:       [7]string{"الاحد", "الاثنين", "الثلاثاء", "الاربعاء", "الخميس", "الجمعة", "السبت"},
		abbrDays:   [7]string{"الاحد", "الاثنين", "الثلاثاء", "الاربعاء", "الخميس", "الجمعة", "السبت"},
		am:         "ص", pm: "م",
	}
	namesBulgarian = dateNames{
		months:     [12]string{"Януари", "Февруари", "Март", "Април", "Май", "Юни", "Юли", "Август", "Септември", "Октомври", "Ноември", "Декември"},
		abbrMonths: [12]string{"Януари", "Февруари", "Март", "Април", "Май", "Юни", "Юли", "Август", "Септември", "Октомври", "Ноември", "Декември"},
		days:       [7]string{"неделя", "понеделник", "вторник", "сряда", "четвъртък", "петък", "събота"},
		abbrDays:   [7]string{"неделя", "понеделник", "вторник", "сряда", "четвъртък", "петък", "събота"},
	}
	namesCatalan = dateNames{
		months:     [12]string{"gener", "febrer", "març", "abril", "maig", "juny", "juliol", "agost", "setembre", "octubre", "novembre", "desembre"},
		abbrMonths: [12]string{"gen", "feb", "març", "abr", "maig", "juny", "jul", "ag", "set", "oct", "nov", "des"},
		days:       [7]string{"diumenge", "dilluns", "dimarts", "dimecres", "dijous", "divendres", "dissabte"},
		abbrDays:   [7]string{"dg.", "dl.", "dt.", "dc.", "dj.", "dv.", "ds."},
	}
	namesChinese = dateNames{
		months:     [12]string{"一月", "二月", "三月", "四月", "五月", "六月", "七月", "八月", "九月", "十月", "十一月", "十二月"},
		abbrMonths: [12]string{"一月", "二月", "三月", "四月", "五月", "六月", "七月", "八月", "九月", "十月", "十一月", "十二月"},
		days:       [7]string{"星期日", "星期一", "星期二", "星期三", "星期四", "星期五", "星期六"},
		abbrDays:   [7]string{"星期日", "星期一", "星期二", "星期三", "星期四", "星期五", "星期六"},
		am:         "上午", pm: "下午",
	}
	namesCzech = dateNames{
		months:         [12]string{"leden", "únor", "březen", "duben", "květen", "červen", "červenec", "srpen", "září", "říjen", "listopad", "prosinec"},
		abbrMonths:     [12]string{"I", "II", "III", "IV", "V", "VI", "VII", "VIII", "IX", "X", "XI", "XII"},
		genitiveMonths: [12]string{"ledna", "února", "března", "dubna", "května", "června", "července", "srpna", "září", "října", "listopadu", "prosince"},
		days:           [7]string{"neděle", "pondělí", "úterý", "středa", "čtvrtek", "pátek", "sobota"},
		abbrDays:       [7]string{"ne", "po", "út", "st", "čt", "pá", "so"},
		am:             "dop.", pm: "odp.",
	}
	namesDanish = dateNames{
		months:     [12]string{"januar", "februar", "marts", "april", "maj", "juni", "juli", "august", "september", "oktober", "november", "december"},
		abbrMonths: [12]string{"jan", "feb", "mar", "apr", "maj", "jun", "jul", "aug", "sep", "okt", "nov", "dec"},
		days:       [7]string{"søndag", "mandag", "tirsdag", "onsdag", "torsdag", "fredag", "lørdag"},
		abbrDays:   [7]string{"sø", "ma", "ti", "on", "to", "fr", "lø"},
	}
	namesGerman = dateNames{
		months:     [12]string{"Januar", "Februar", "März", "April", "Mai", "Juni", "Juli", "August", "September", "Oktober", "November", "Dezember"},
		abbrMonths: [12]string{"Jan", "Feb", "Mrz", "Apr", "Mai", "Jun", "Jul", "Aug", "Sep", "Okt", "Nov", "Dez"},
		days:       [7]string{"Sonntag", "Montag", "Dienstag", "Mittwoch", "Donnerstag", "Freitag", "Samstag"},
		abbrDays:   [7]string{"So", "Mo", "Di", "Mi", "Do", "Fr", "Sa"},
	}
	namesGreek = dateNames{
		months:     [12]string{"Ιανουάριος", "Φεβρουάριος", "Μάρτιος", "Απρίλιος", "Μάιος", "Ιούνιος", "Ιούλιος", "Αύγουστος", "Σεπτέμβριος", "Οκτώβριος", "Νοέμβριος", "Δεκέμβριος"},
		abbrMonths: [12]string{"Ιαν", "Φεβ", "Μαρ", "Απρ", "Μαϊ", "Ιουν", "Ιουλ", "Αυγ", "Σεπ", "Οκτ", "Νοε", "Δεκ"},
		days:       [7]string{"Κυριακή", "Δευτέρα", "Τρίτη", "Τετάρτη", "Πέμπτη", "Παρασκευή", "Σάββατο"},
		abbrDays:   [7]string{"Κυρ", "Δευ", "Τρι", "Τετ", "Πεμ", "Παρ", "Σαβ"},
		am:         "πμ", pm: "μμ",
	}
	namesEnglish = dateNames{
		months:     [12]string{"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"},
		abbrMonths: [12]string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"},
		days:       [7]string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"},
		abbrDays:   [7]string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"},
		am:         "AM", pm: "PM",
	}
	namesSpanish = dateNames{
		months:     [12]string{"enero", "febrero", "marzo", "abril", "mayo", "junio", "julio", "agosto", "septiembre", "octubre", "noviembre", "diciembre"},
		abbrMonths: [12]string{"ene", "feb", "mar", "abr", "may", "jun", "jul", "ago", "sep", "oct", "nov", "dic"},
		days:       [7]string{"domingo", "lunes", "martes", "miércoles", "jueves", "viernes", "sábado"},
		abbrDays:   [7]string{"dom", "lun", "mar", "mié", "jue", "vie", "sáb"},
	}
	namesFinnish = dateNames{
		months:     [12]string{"tammikuu", "helmikuu", "maaliskuu", "huhtikuu", "toukokuu", "kesäkuu", "heinäkuu", "elokuu", "syyskuu", "lokakuu", "marraskuu", "joulukuu"},
		abbrMonths: [12]string{"tammi", "helmi", "maalis", "huhti", "touko", "kesä", "heinä", "elo", "syys", "loka", "marras", "joulu"},
		days:       [7]string{"sunnuntai", "maanantai", "tiistai", "keskiviikko", "torstai", "perjantai", "lauantai"},
		abbrDays:   [7]string{"su", "ma", "ti", "ke", "to", "pe", "la"},
	}
	namesFrench = dateNames{
		months:     [12]string{"janvier", "février", "mars", "avril", "mai", "juin", "juillet", "août", "septembre", "octobre", "novembre", "décembre"},
		abbrMonths: [12]string{"janv.", "févr.", "mars", "avr.", "mai", "juin", "juil.", "août", "sept.", "oct.", "nov.", "déc."},
		days:       [7]string{"dimanche", "lundi", "mardi", "mercredi", "jeudi", "vendredi", "samedi"},
		abbrDays:   [7]string{"dim.", "lun.", "mar.", "mer.", "jeu.", "ven.", "sam."},
	}
	namesHebrew = dateNames{
		months:     [12]string{"ינואר", "פברואר", "מרץ", "אפריל", "מאי", "יוני", "יולי", "אוגוסט", "ספטמבר", "אוקטובר", "נובמבר", "דצמבר"},
		abbrMonths: [12]string{"ינואר", "פברואר", "מרץ", "אפריל", "מאי", "יוני", "יולי", "אוגוסט", "ספטמבר", "אוקטובר", "נובמבר", "דצמבר"},
		days:       [7]string{"יום\u00a0ראשון", "יום\u00a0שני", "יום\u00a0שלישי", "יום\u00a0רביעי", "יום\u00a0חמישי", "יום\u00a0שישי", "שבת"},
		abbrDays:   [7]string{"א", "ב", "ג", "ד", "ה", "ו", "ש"},
		am:         "AM", pm: "PM",
	}
	namesHungarian = dateNames{
		months:     [12]string{"január", "február", "március", "április", "május", "június", "július", "augusztus", "szeptember", "október", "november", "december"},
		abbrMonths: [12]string{"jan.", "febr.", "márc.", "ápr.", "máj.", "jún.", "júl.", "aug.", "szept.", "okt.", "nov.", "dec."},
		days:       [7]string{"vasárnap", "hétfő", "kedd", "szerda", "csütörtök", "péntek", "szombat"},
		abbrDays:   [7]string{"V", "H", "K", "Sze", "Cs", "P", "Szo"},
		am:         "de.", pm: "du.",
	}
	namesIcelandic = dateNames{
		months:     [12]string{"janúar", "febrúar", "mars", "apríl", "maí", "júní", "júlí", "ágúst", "september", "október", "nóvember", "desember"},
		abbrMonths: [12]string{"jan.", "feb.", "mar.", "apr.", "maí", "jún.", "júl.", "ágú.", "sep.", "okt.", "nóv.", "des."},
		days:       [7]string{"sunnudagur", "mánudagur", "þriðjudagur", "miðvikudagur", "fimmtudagur", "föstudagur", "laugardagur"},
		abbrDays:   [7]string{"sun.", "mán.", "þri.", "mið.", "fim.", "fös.", "lau."},
	}
	namesItalian = dateNames{
		months:     [12]string{"gennaio", "febbraio", "marzo", "aprile", "maggio", "giugno", "luglio", "agosto", "settembre", "ottobre", "novembre", "dicembre"},
		abbrMonths: [12]string{"gen", "feb", "mar", "apr", "mag", "giu", "lug", "ago", "set", "ott", "nov", "dic"},
		days:       [7]string{"domenica", "lunedì", "martedì", "mercoledì", "giovedì", "venerdì", "sabato"},
		abbrDays:   [7]string{"dom", "lun", "mar", "mer", "gio", "ven", "sab"},
	}
	namesJapanese = dateNames{
		months:     [12]string{"1月", "2月", "3月", "4月", "5月", "6月", "7月", "8月", "9月", "10月", "11月", "12月"},
		abbrMonths: [12]string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12"},
		days:       [7]string{"日曜日", "月曜日", "火曜日", "水曜日", "木曜日", "金曜日", "土曜日"},
		abbrDays:   [7]string{"日", "月", "火", "水", "木", "金", "土"},
		am:         "午前", pm: "午後",
	}
	namesKorean = dateNames{
		months:     [12]string{"1월", "2월", "3월", "4월", "5월", "6월", "7월", "8월", "9월", "10월", "11월", "12월"},
		abbrMonths: [12]string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12"},
		days:       [7]string{"일요일", "월요일", "화요일", "수요일", "목요일", "금요일", "토요일"},
		abbrDays:   [7]string{"일", "월", "화", "수", "목", "금", "토"},
		am:         "오전", pm: "오후",
	}
	namesDutch = dateNames{
		months:     [12]string{"januari", "februari", "maart", "april", "mei", "juni", "juli", "augustus", "september", "oktober", "november", "december"},
		abbrMonths: [12]string{"jan", "feb", "mrt", "apr", "mei", "jun", "jul", "aug", "sep", "okt", "nov", "dec"},
		days:       [7]string{"zondag", "maandag", "dinsdag", "woensdag", "donderdag", "vrijdag", "zaterdag"},
		abbrDays:   [7]string{"zo", "ma", "di", "wo", "do", "vr", "za"},
	}
	namesNorwegian = dateNames{
		months:     [12]string{"januar", "februar", "mars", "april", "mai", "juni", "juli", "august", "september", "oktober", "november", "desember"},
		abbrMonths: [12]string{"jan", "feb", "mar", "apr", "mai", "jun", "jul", "aug", "sep", "okt", "nov", "des"},
		days:       [7]string{"søndag", "mandag", "tirsdag", "onsdag", "torsdag", "fredag", "lørdag"},
		abbrDays:   [7]string{"sø", "ma", "ti", "on", "to", "fr", "lø"},
	}
	namesPolish = dateNames{
		months:         [12]string{"styczeń", "luty", "marzec", "kwiecień", "maj", "czerwiec", "lipiec", "sierpień", "wrzesień", "październik", "listopad", "grudzień"},
		abbrMonths:     [12]string{"sty", "lut", "mar", "kwi", "maj", "cze", "lip", "sie", "wrz", "paź", "lis", "gru"},
		genitiveMonths: [12]string{"stycznia", "lutego", "marca", "kwietnia", "maja", "czerwca", "lipca", "sierpnia", "września", "października", "listopada", "grudnia"},
		days:           [7]string{"niedziela", "poniedziałek", "wtorek", "środa", "czwartek", "piątek", "sobota"},
		abbrDays:       [7]string{"N", "Pn", "Wt", "śr", "Cz", "Pt", "So"},
	}
	namesPortuguese = dateNames{
		months:     [12]string{"janeiro", "fevereiro", "março", "abril", "maio", "junho", "julho", "agosto", "setembro", "outubro", "novembro", "dezembro"},
		abbrMonths: [12]string{"jan", "fev", "mar", "abr", "mai", "jun", "jul", "ago", "set", "out", "nov", "dez"},
		days:       [7]string{"domingo", "segunda-feira", "terça-feira", "quarta-feira", "quinta-feira", "sexta-feira", "sábado"},
		abbrDays:   [7]string{"dom", "seg", "ter", "qua", "qui", "sex", "sáb"},
	}
	namesRomansh = dateNames{
		months:     [12]string{"schaner", "favrer", "mars", "avrigl", "matg", "zercladur", "fanadur", "avust", "settember", "october", "november", "december"},
		abbrMonths: [12]string{"schan", "favr", "mars", "avr", "matg", "zercl", "fan", "avust", "sett", "oct", "nov", "dec"},
		days:       [7]string{"dumengia", "glindesdi", "mardi", "mesemna", "gievgia", "venderdi", "sonda"},
		abbrDays:   [7]string{"du", "gli", "ma", "me", "gie", "ve", "so"},
	}
	namesRomanian = dateNames{
		months:     [12]string{"ianuarie", "februarie", "martie", "aprilie", "mai", "iunie", "iulie", "august", "septembrie", "octombrie", "noiembrie", "decembrie"},
		abbrMonths: [12]string{"ian.", "feb.", "mar.", "apr.", "mai.", "iun.", "iul.", "aug.", "sep.", "oct.", "nov.", "dec."},
		days:       [7]string{"duminică", "luni", "marți", "miercuri", "joi", "vineri", "sâmbătă"},
		abbrDays:   [7]string{"D", "L", "Ma", "Mi", "J", "V", "S"},
	}
	namesRussian = dateNames{
		months:         [12]string{"Январь", "Февраль", "Март", "Апрель", "Май", "Июнь", "Июль", "Август", "Сентябрь", "Октябрь", "Ноябрь", "Декабрь"},
		abbrMonths:     [12]string{"янв", "фев", "мар", "апр", "май", "июн", "июл", "авг", "сен", "окт", "ноя", "дек"},
		genitiveMonths: [12]string{"января", "февраля", "марта", "апреля", "мая", "июня", "июля", "августа", "сентября", "октября", "ноября", "декабря"},
		days:           [7]string{"воскресенье", "понедельник", "вторник", "среда", "четверг", "пятница", "суббота"},
		abbrDays:       [7]string{"Вс", "Пн", "Вт", "Ср", "Чт", "Пт", "Сб"},
	}
	namesCroatian = dateNames{
		months:         [12]string{"siječanj", "veljača", "ožujak", "travanj", "svibanj", "lipanj", "srpanj", "kolovoz", "rujan", "listopad", "studeni", "prosinac"},
		abbrMonths:     [12]string{"sij", "vlj", "ožu", "tra", "svi", "lip", "srp", "kol", "ruj", "lis", "stu", "pro"},
		genitiveMonths: [12]string{"siječnja", "veljače", "ožujka", "travnja", "svibnja", "lipnja", "srpnja", "kolovoza", "rujna", "listopada", "studenog", "prosinca"},
		days:           [7]string{"nedjelja", "ponedjeljak", "utorak", "srijeda", "četvrtak", "petak", "subota"},
		abbrDays:       [7]string{"ned", "pon", "uto", "sri", "čet", "pet", "sub"},
	}
	namesSlovak = dateNames{
		months:     [12]string{"január", "február", "marec", "apríl", "máj", "jún", "júl", "august", "september", "október", "november", "december"},
		abbrMonths: [12]string{"I", "II", "III", "IV", "V", "VI", "VII", "VIII", "IX", "X", "XI", "XII"},
		days:       [7]string{"nedeľa", "pondelok", "utorok", "streda", "štvrtok", "piatok", "sobota"},
		abbrDays:   [7]string{"ne", "po", "ut", "st", "št", "pi", "so"},
	}
	namesAlbanian = dateNames{
		months:     [12]string{"janar", "shkurt", "mars", "prill", "maj", "qershor", "korrik", "gusht", "shtator", "tetor", "nëntor", "dhjetor"},
		abbrMonths: [12]string{"Jan", "Shk", "Mar", "Pri", "Maj", "Qer", "Kor", "Gsh", "Sht", "Tet", "Nën", "Dhj"},
		days:       [7]string{"e diel", "e hënë", "e martë", "e mërkurë", "e enjte", "e premte", "e shtunë"},
		abbrDays:   [7]string{"Die", "Hën", "Mar", "Mër", "Enj", "Pre", "Sht"},
		am:         "PD", pm: "MD",
	}
	namesSwedish = dateNames{
		months:     [12]string{"januari", "februari", "mars", "april", "maj", "juni", "juli", "augusti", "september", "oktober", "november", "december"},
		abbrMonths: [12]string{"jan", "feb", "mar", "apr", "maj", "jun", "jul", "aug", "sep", "okt", "nov", "dec"},
		days:       [7]string{"söndag", "måndag", "tisdag", "onsdag", "torsdag", "fredag", "lördag"},
		abbrDays:   [7]string{"sö", "må", "ti", "on", "to", "fr", "lö"},
	}
	namesThai = dateNames{
		months:     [12]string{"มกราคม", "กุมภาพันธ์", "มีนาคม", "เมษายน", "พฤษภาคม", "มิถุนายน", "กรกฎาคม", "สิงหาคม", "กันยายน", "ตุลาคม", "พฤศจิกายน", "ธันวาคม"},
		abbrMonths: [12]string{"ม.ค.", "ก.พ.", "มี.ค.", "เม.ย.", "พ.ค.", "มิ.ย.", "ก.ค.", "ส.ค.", "ก.ย.", "ต.ค.", "พ.ย.", "ธ.ค."},
		days:       [7]string{"อาทิตย์", "จันทร์", "อังคาร", "พุธ", "พฤหัสบดี", "ศุกร์", "เสาร์"},
		abbrDays:   [7]string{"อา.", "จ.", "อ.", "พ.", "พฤ.", "ศ.", "ส."},
		am:         "AM", pm: "PM",
	}
	namesTurkish = dateNames{
		months:     [12]string{"Ocak", "Şubat", "Mart", "Nisan", "Mayıs", "Haziran", "Temmuz", "Ağustos", "Eylül", "Ekim", "Kasım", "Aralık"},
		abbrMonths: [12]string{"Oca", "Şub", "Mar", "Nis", "May", "Haz", "Tem", "Ağu", "Eyl", "Eki", "Kas", "Ara"},
		days:       [7]string{"Pazar", "Pazartesi", "Salı", "Çarşamba", "Perşembe", "Cuma", "Cumartesi"},
		abbrDays:   [7]string{"Paz", "Pzt", "Sal", "Çar", "Per", "Cum", "Cmt"},
	}
	namesUrdu = dateNames{
		months:     [12]string{"جنورى", "فرورى", "مارچ", "اپريل", "مئ", "جون", "جولاٸ", "اگست", "ستمبر", "اکتوبر", "نومبر", "دسمبر"},
		abbrMonths: [12]string{"جنورى", "فرورى", "مارچ", "اپريل", "مئ", "جون", "جولاٸ", "اگست", "ستمبر", "اکتوبر", "نومبر", "دسمبر"},
		days:       [7]string{"اتوار", "پير", "منگل", "بدھ", "جمعرات", "جمعه", "هفته"},
		abbrDays:   [7]string{"اتوار", "پير", "منگل", "بدھ", "جمعرات", "جمعه", "هفته"},
		am:         "AM", pm: "PM",
	}
	namesIndonesian = dateNames{
		months:     [12]string{"Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "Nopember", "Desember"},
		abbrMonths: [12]string{"Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agust", "Sep", "Okt", "Nop", "Des"},
		days:       [7]string{"Minggu", "Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu"},
		abbrDays:   [7]string{"Minggu", "Sen", "Sel", "Rabu", "Kamis", "Jumat", "Sabtu"},
	}
	namesUkrainian = dateNames{
		months:         [12]string{"Січень", "Лютий", "Березень", "Квітень", "Травень", "Червень", "Липень", "Серпень", "Вересень", "Жовтень", "Листопад", "Грудень"},
		abbrMonths:     [12]string{"Січ", "Лют", "Бер", "Кві", "Тра", "Чер", "Лип", "Сер", "Вер", "Жов", "Лис", "Гру"},
		genitiveMonths: [12]string{"січня", "лютого", "березня", "квітня", "травня", "червня", "липня", "серпня", "вересня", "жовтня", "листопада", "грудня"},
		days:           [7]string{"неділя", "понеділок", "вівторок", "середа", "четвер", "п'ятниця", "субота"},
		abbrDays:       [7]string{"Нд", "Пн", "Вт", "Ср", "Чт", "Пт", "Сб"},
	}
	namesBelarusian = dateNames{
		months:         [12]string{"Студзень", "Люты", "Сакавік", "Красавік", "Май", "Чэрвень", "Ліпень", "Жнівень", "Верасень", "Кастрычнік", "Лістапад", "Снежань"},
		abbrMonths:     [12]string{"Сту", "Лют", "Сак", "Кра", "Май", "Чэр", "Ліп", "Жні", "Вер", "Кас", "Ліс", "Сне"},
		genitiveMonths: [12]string{"студзеня", "лютага", "сакавіка", "красавіка", "мая", "чэрвеня", "ліпеня", "жніўня", "верасня", "кастрычніка", "лістапада", "снежня"},
		days:           [7]string{"нядзеля", "панядзелак", "аўторак", "серада", "чацвер", "пятніца", "субота"},
		abbrDays:       [7]string{"нд", "пн", "аў", "ср", "чц", "пт", "сб"},
	}
	namesSlovenian = dateNames{
		months:     [12]string{"januar", "februar", "marec", "april", "maj", "junij", "julij", "avgust", "september", "oktober", "november", "december"},
		abbrMonths: [12]string{"jan", "feb", "mar", "apr", "maj", "jun", "jul", "avg", "sep", "okt", "nov", "dec"},
		days:       [7]string{"nedelja", "ponedeljek", "torek", "sreda", "četrtek", "petek", "sobota"},
		abbrDays:   [7]string{"ned", "pon", "tor", "sre", "čet", "pet", "sob"},
	}
	namesEstonian = dateNames{
		months:     [12]string{"jaanuar", "veebruar", "märts", "aprill", "mai", "juuni", "juuli", "august", "september", "oktoober", "november", "detsember"},
		abbrMonths: [12]string{"jaan", "veebr", "märts", "apr", "mai", "juuni", "juuli", "aug", "sept", "okt", "nov", "dets"},
		days:       [7]string{"pühapäev", "esmaspäev", "teisipäev", "kolmapäev", "neljapäev", "reede", "laupäev"},
		abbrDays:   [7]string{"P", "E", "T", "K", "N", "R", "L"},
		am:         "EL", pm: "PL",
	}
	namesLatvian = dateNames{
		months:     [12]string{"janvāris", "februāris", "marts", "aprīlis", "maijs", "jūnijs", "jūlijs", "augusts", "septembris", "oktobris", "novembris", "decembris"},
		abbrMonths: [12]string{"Jan", "Feb", "Mar", "Apr", "Mai", "Jūn", "Jūl", "Aug", "Sep", "Okt", "Nov", "Dec"},
		days:       [7]string{"svētdiena", "pirmdiena", "otrdiena", "trešdiena", "ceturtdiena", "piektdiena", "sestdiena"},
		abbrDays:   [7]string{"Sv", "Pr", "Ot", "Tr", "Ce", "Pk", "Se"},
	}
	namesLithuanian = dateNames{
		months:         [12]string{"sausis", "vasaris", "kovas", "balandis", "gegužė", "birželis", "liepa", "rugpjūtis", "rugsėjis", "spalis", "lapkritis", "gruodis"},
		abbrMonths:     [12]string{"Sau", "Vas", "Kov", "Bal", "Geg", "Bir", "Lie", "Rgp", "Rgs", "Spl", "Lap", "Grd"},
		genitiveMonths: [12]string{"sausio", "vasario", "kovo", "balandžio", "gegužės", "birželio", "liepos", "rugpjūčio", "rugsėjo", "spalio", "lapkričio", "gruodžio"},
		days:           [7]string{"sekmadienis", "pirmadienis", "antradienis", "trečiadienis", "ketvirtadienis", "penktadienis", "šeštadienis"},
		abbrDays:       [7]string{"Sk", "Pr", "An", "Tr", "Kt", "Pn", "Št"},
	}
	namesPersian = dateNames{
		months:     [12]string{"ژانویه", "فوریه", "مارس", "آوریل", "مه", "ژوئن", "ژوئیه", "اوت", "سپتامبر", "اکتبر", "نوامبر", "دسامبر"},
		abbrMonths: [12]string{"ژانویه", "فوریه", "مارس", "آوریل", "مه", "ژوئن", "ژوئیه", "اوت", "سپتامبر", "اکتبر", "نوامبر", "دسامبر"},
		days:       [7]string{"یک\u200cشنبه", "دوشنبه", "سه\u200cشنبه", "چهارشنبه", "پنج\u200cشنبه", "جمعه", "شنبه"},
		abbrDays:   [7]string{"یک\u200cشنبه", "دوشنبه", "سه\u200cشنبه", "چهارشنبه", "پنج\u200cشنبه", "جمعه", "شنبه"},
		am:         "ق.ظ", pm: "ب.ظ",
	}
	namesVietnamese = dateNames{
		months:     [12]string{"tháng một", "tháng hai", "tháng ba", "tháng tư", "tháng năm", "tháng sáu", "tháng bảy", "tháng tám", "tháng chín", "tháng mười", "tháng mười một", "tháng mười hai"},
		abbrMonths: [12]string{"th1", "th2", "th3", "th4", "th5", "th6", "th7", "th8", "th9", "th10", "th11", "th12"},
		days:       [7]string{"chủ nhật", "thứ hai", "thứ ba", "thứ tư", "thứ năm", "thứ sáu", "thứ bảy"},
		abbrDays:   [7]string{"cn", "hai", "ba", "tư", "năm", "sáu", "bảy"},
		am:         "SA", pm: "CH",
	}
	namesArmenian = dateNames{
		months:         [12]string{"Հունվար", "Փետրվար", "Մարտ", "Ապրիլ", "Մայիս", "Հունիս", "Հուլիս", "Օգոստոս", "Սեպտեմբեր", "Հոկտեմբեր", "Նոյեմբեր", "Դեկտեմբեր"},
		abbrMonths:     [12]string{"ՀՆՎ", "ՓՏՎ", "ՄՐՏ", "ԱՊՐ", "ՄՅՍ", "ՀՆՍ", "ՀԼՍ", "ՕԳՍ", "ՍԵՊ", "ՀՈԿ", "ՆՈՅ", "ԴԵԿ"},
		genitiveMonths: [12]string{"հունվարի", "փետրվարի", "մարտի", "ապրիլի", "մայիսի", "հունիսի", "հուլիսի", "օգոստոսի", "սեպտեմբերի", "հոկտեմբերի", "նոյեմբերի", "դեկտեմբերի"},
		days:           [7]string{"Կիրակի", "Երկուշաբթի", "Երեքշաբթի", "Չորեքշաբթի", "Հինգշաբթի", "ՈՒրբաթ", "Շաբաթ"},
		abbrDays:       [7]string{"Կիր", "Երկ", "Երք", "Չրք", "Հնգ", "ՈՒր", "Շբթ"},
	}
	namesAzeri = dateNames{
		months:     [12]string{"Yanvar", "Fevral", "Mart", "Aprel", "May", "İyun", "İyul", "Avgust", "Sentyabr", "Oktyabr", "Noyabr", "Dekabr"},
		abbrMonths: [12]string{"Yan", "Fev", "Mar", "Apr", "May", "İyun", "İyul", "Avg", "Sen", "Okt", "Noy", "Dek"},
		days:       [7]string{"Bazar", "Bazar\u00a0ertəsi", "Çərşənbə\u00a0axşamı", "Çərşənbə", "Cümə\u00a0axşamı", "Cümə", "Şənbə"},
		abbrDays:   [7]string{"B", "Be", "Ça", "Ç", "Ca", "C", "Ş"},
	}
	namesBasque = dateNames{
		months:     [12]string{"urtarrila", "otsaila", "martxoa", "apirila", "maiatza", "ekaina", "uztaila", "abuztua", "iraila", "urria", "azaroa", "abendua"},
		abbrMonths: [12]string{"urt.", "ots.", "mar.", "api.", "mai.", "eka.", "uzt.", "abu.", "ira.", "urr.", "aza.", "abe."},
		days:       [7]string{"igandea", "astelehena", "asteartea", "asteazkena", "osteguna", "ostirala", "larunbata"},
		abbrDays:   [7]string{"ig.", "al.", "as.", "az.", "og.", "or.", "lr."},
	}
	namesFYROMacedonian = dateNames{
		months:     [12]string{"јануари", "февруари", "март", "април", "мај", "јуни", "јули", "август", "септември", "октомври", "ноември", "декември"},
		abbrMonths: [12]string{"јан", "фев", "мар", "апр", "мај", "јун", "јул", "авг", "сеп", "окт", "ное", "дек"},
		days:       [7]string{"недела", "понеделник", "вторник", "среда", "четврток", "петок", "сабота"},
		abbrDays:   [7]string{"нед", "пон", "втр", "срд", "чет", "пет", "саб"},
	}
	namesAfrikaans = dateNames{
		months:     [12]string{"Januarie", "Februarie", "Maart", "April", "Mei", "Junie", "Julie", "Augustus", "September", "Oktober", "November", "Desember"},
		abbrMonths: [12]string{"Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Aug", "Sep", "Okt", "Nov", "Des"},
		days:       [7]string{"Sondag", "Maandag", "Dinsdag", "Woensdag", "Donderdag", "Vrydag", "Saterdag"},
		abbrDays:   [7]string{"Son", "Maan", "Dins", "Woen", "Dond", "Vry", "Sat"},
		am:         "", pm: "nm",
	}
	namesGeorgian = dateNames{
		months:     [12]string{"იანვარი", "თებერვალი", "მარტი", "აპრილი", "მაისი", "ივნისი", "ივლისი", "აგვისტო", "სექტემბერი", "ოქტომბერი", "ნოემბერი", "დეკემბერი"},
		abbrMonths: [12]string{"იან", "თებ", "მარ", "აპრ", "მაის", "ივნ", "ივლ", "აგვ", "სექ", "ოქტ", "ნოემ", "დეკ"},
		days:       [7]string{"კვირა", "ორშაბათი", "სამშაბათი", "ოთხშაბათი", "ხუთშაბათი", "პარასკევი", "შაბათი"},
		abbrDays:   [7]string{"კვირა", "ორშაბათი", "სამშაბათი", "ოთხშაბათი", "ხუთშაბათი", "პარასკევი", "შაბათი"},
	}
	namesFaeroese = dateNames{
		months:     [12]string{"januar", "februar", "mars", "apríl", "mai", "juni", "juli", "august", "september", "oktober", "november", "desember"},
		abbrMonths: [12]string{"jan", "feb", "mar", "apr", "mai", "jun", "jul", "aug", "sep", "okt", "nov", "des"},
		days:       [7]string{"sunnudagur", "mánadagur", "týsdagur", "mikudagur", "hósdagur", "fríggjadagur", "leygardagur"},
		abbrDays:   [7]string{"sun", "mán", "týs", "mik", "hós", "frí", "leyg"},
	}
	namesHindi = dateNames{
		months:     [12]string{"जनवरी", "फरवरी", "मार्च", "अप्रैल", "मई", "जून", "जुलाई", "अगस्त", "सितम्बर", "अक्तूबर", "नवम्बर", "दिसम्बर"},
		abbrMonths: [12]string{"जनवरी", "फरवरी", "मार्च", "अप्रैल", "मई", "जून", "जुलाई", "अगस्त", "सितम्बर", "अक्तूबर", "नवम्बर", "दिसम्बर"},
		days:       [7]string{"रविवार", "सोमवार", "मंगलवार", "बुधवार", "गुरुवार", "शुक्रवार", "शनिवार"},
		abbrDays:   [7]string{"रवि.", "सोम.", "मंगल.", "बुध.", "गुरु.", "शुक्र.", "शनि."},
		am:         "पूर्वाह्न", pm: "अपराह्न",
	}
	namesMalay = dateNames{
		months:     [12]string{"Januari", "Februari", "Mac", "April", "Mei", "Jun", "Julai", "Ogos", "September", "Oktober", "November", "Disember"},
		abbrMonths: [12]string{"Jan", "Feb", "Mac", "Apr", "Mei", "Jun", "Jul", "Ogos", "Sept", "Okt", "Nov", "Dis"},
		days:       [7]string{"Ahad", "Isnin", "Selasa", "Rabu", "Khamis", "Jumaat", "Sabtu"},
		abbrDays:   [7]string{"Ahad", "Isnin", "Sel", "Rabu", "Khamis", "Jumaat", "Sabtu"},
	}
	namesKazakh = dateNames{
		months:     [12]string{"қаңтар", "ақпан", "наурыз", "сәуір", "мамыр", "маусым", "шілде", "тамыз", "қыркүйек", "қазан", "қараша", "желтоқсан"},
		abbrMonths: [12]string{"Қаң", "Ақп", "Нау", "Сәу", "Мам", "Мау", "Шіл", "Там", "Қыр", "Қаз", "Қар", "Жел"},
		days:       [7]string{"Жексенбі", "Дүйсенбі", "Сейсенбі", "Сәрсенбі", "Бейсенбі", "Жұма", "Сенбі"},
		abbrDays:   [7]string{"Жк", "Дс", "Сс", "Ср", "Бс", "Жм", "Сн"},
	}
	namesKyrgyz = dateNames{
		months:     [12]string{"Январь", "Февраль", "Март", "Апрель", "Май", "Июнь", "Июль", "Август", "Сентябрь", "Октябрь", "Ноябрь", "Декабрь"},
		abbrMonths: [12]string{"Янв", "Фев", "Мар", "Апр", "Май", "Июн", "Июл", "Авг", "Сен", "Окт", "Ноя", "Дек"},
		days:       [7]string{"Жекшемби", "Дүйшөмбү", "Шейшемби", "Шаршемби", "Бейшемби", "Жума", "Ишемби"},
		abbrDays:   [7]string{"Жш", "Дш", "Шш", "Шр", "Бш", "Жм", "Иш"},
	}
	namesUzbek = dateNames{
		months:     [12]string{"yanvar", "fevral", "mart", "aprel", "may", "iyun", "iyul", "avgust", "sentyabr", "oktyabr", "noyabr", "dekabr"},
		abbrMonths: [12]string{"yanvar", "fevral", "mart", "aprel", "may", "iyun", "iyul", "avgust", "sentyabr", "oktyabr", "noyabr", "dekabr"},
		days:       [7]string{"yakshanba", "dushanba", "seshanba", "chorshanba", "payshanba", "juma", "shanba"},
		abbrDays:   [7]string{"yak.", "dsh.", "sesh.", "chr.", "psh.", "jm.", "sh."},
	}
	namesTatar = dateNames{
		months:     [12]string{"Гыйнварь", "Февраль", "Март", "Апрель", "Май", "Июнь", "Июль", "Август", "Сентябрь", "Октябрь", "Ноябрь", "Декабрь"},
		abbrMonths: [12]string{"Гыйнв", "Фев", "Мар", "Апр", "Май", "Июн", "Июл", "Авг", "Сен", "Окт", "Ноя", "Дек"},
		days:       [7]string{"Якшәмбе", "Дүшәмбе", "Сишәмбе", "Чәршәмбе", "Пәнҗешәмбе", "Җомга", "Шимбә"},
		abbrDays:   [7]string{"Якш", "Дүш", "Сиш", "Чәрш", "Пәнҗ", "Җом", "Шим"},
	}
	namesBangla = dateNames{
		months:     [12]string{"জানুয়ারী", "ফেব্রুয়ারী", "মার্চ", "এপ্রিল", "মে", "জুন", "জুলাই", "আগস্ট", "সেপ্টেম্বর", "অক্টোবর", "নভেম্বর", "ডিসেম্বর"},
		abbrMonths: [12]string{"জানু.", "ফেব্রু.", "মার্চ", "এপ্রিল", "মে", "জুন", "জুলাই", "আগ.", "সেপ্টে.", "অক্টো.", "নভে.", "ডিসে."},
		days:       [7]string{"রবিবার", "সোমবার", "মঙ্গলবার", "বুধবার", "বৃহস্পতিবার", "শুক্রবার", "শনিবার"},
		abbrDays:   [7]string{"রবি.", "সোম.", "মঙ্গল.", "বুধ.", "বৃহস্পতি.", "শুক্র.", "শনি."},
		am:         "AM", pm: "PM",
	}
	namesPunjabi = dateNames{
		months:     [12]string{"ਜਨਵਰੀ", "ਫ਼ਰਵਰੀ", "ਮਾਰਚ", "ਅਪ੍ਰੈਲ", "ਮਈ", "ਜੂਨ", "ਜੁਲਾਈ", "ਅਗਸਤ", "ਸਤੰਬਰ", "ਅਕਤੂਬਰ", "ਨਵੰਬਰ", "ਦਸੰਬਰ"},
		abbrMonths: [12]string{"ਜਨਵਰੀ", "ਫ਼ਰਵਰੀ", "ਮਾਰਚ", "ਅਪ੍ਰੈਲ", "ਮਈ", "ਜੂਨ", "ਜੁਲਾਈ", "ਅਗਸਤ", "ਸਤੰਬਰ", "ਅਕਤੂਬਰ", "ਨਵੰਬਰ", "ਦਸੰਬਰ"},
		days:       [7]string{"ਐਤਵਾਰ", "ਸੋਮਵਾਰ", "ਮੰਗਲਵਾਰ", "ਬੁਧਵਾਰ", "ਵੀਰਵਾਰ", "ਸ਼ੁੱਕਰਵਾਰ", "ਸ਼ਨੀਚਰਵਾਰ"},
		abbrDays:   [7]string{"ਐਤ.", "ਸੋਮ.", "ਮੰਗਲ.", "ਬੁਧ.", "ਵੀਰ.", "ਸ਼ੁਕਰ.", "ਸ਼ਨੀ."},
		am:         "ਸਵੇਰੇ", pm: "ਸ਼ਾਮ",
	}
	namesGujarati = dateNames{
		months:     [12]string{"જાન્યુઆરી", "ફેબ્રુઆરી", "માર્ચ", "એપ્રિલ", "મે", "જૂન", "જુલાઈ", "ઑગસ્ટ", "સપ્ટેમ્બર", "ઑક્ટ્બર", "નવેમ્બર", "ડિસેમ્બર"},
		abbrMonths: [12]string{"જાન્યુ", "ફેબ્રુ", "માર્ચ", "એપ્રિલ", "મે", "જૂન", "જુલાઈ", "ઑગસ્ટ", "સપ્ટે", "ઑક્ટો", "નવે", "ડિસે"},
		days:       [7]string{"રવિવાર", "સોમવાર", "મંગળવાર", "બુધવાર", "ગુરુવાર", "શુક્રવાર", "શનિવાર"},
		abbrDays:   [7]string{"રવિ", "સોમ", "મંગળ", "બુધ", "ગુરુ", "શુક્ર", "શનિ"},
		am:         "પૂર્વ\u00a0મધ્યાહ્ન", pm: "ઉત્તર\u00a0મધ્યાહ્ન",
	}
	namesTamil = dateNames{
		months:     [12]string{"ஜனவரி", "பெப்ரவரி", "மார்ச்", "ஏப்ரல்", "மே", "ஜூன்", "ஜூலை", "ஆகஸ்ட்", "செப்டம்பர்", "அக்டோபர்", "நவம்பர்", "டிசம்பர்"},
		abbrMonths: [12]string{"ஜன.", "பெப்.", "மார்.", "ஏப்.", "மே", "ஜூன்", "ஜூலை", "ஆக.", "செப்.", "அக்.", "நவ.", "டிச."},
		days:       [7]string{"ஞாயிறு", "திங்கள்", "செவ்வாய்", "புதன்", "வியாழன்", "வெள்ளி", "சனி"},
		abbrDays:   [7]string{"ஞா", "தி", "செ", "பு", "வி", "வெ", "ச"},
		am:         "காலை", pm: "மாலை",
	}
	namesTelugu = dateNames{
		months:     [12]string{"జనవరి", "ఫిబ్రవరి", "మార్చి", "ఏప్రిల్", "మే", "జూన్", "జూలై", "ఆగస్టు", "సెప్టెంబర్", "అక్టోబర్", "నవంబర్", "డిసెంబర్"},
		abbrMonths: [12]string{"జనవరి", "ఫిబ్రవరి", "మార్చి", "ఏప్రిల్", "మే", "జూన్", "జూలై", "ఆగస్టు", "సెప్టెంబర్", "అక్టోబర్", "నవంబర్", "డిసెంబర్"},
		days:       [7]string{"ఆదివారం", "సోమవారం", "మంగళవారం", "బుధవారం", "గురువారం", "శుక్రవారం", "శనివారం"},
		abbrDays:   [7]string{"ఆది.", "సోమ.", "మంగళ.", "బుధ.", "గురు.", "శుక్ర.", "శని."},
		am:         "పూర్వాహ్న", pm: "అపరాహ్న",
	}
	namesKannada = dateNames{
		months:     [12]string{"ಜನವರೀ", "ಫೆಬ್ರವರೀ", "ಮಾರ್ಚ್", "ಎಪ್ರಿಲ್", "ಮೆ", "ಜೂನ್", "ಜುಲೈ", "ಆಗಸ್ಟ್", "ಸಪ್ಟೆಂಬರ್", "ಅಕ್ಟೋಬರ್", "ನವೆಂಬರ್", "ಡಿಸೆಂಬರ್"},
		abbrMonths: [12]string{"ಜನವರೀ", "ಫೆಬ್ರವರೀ", "ಮಾರ್ಚ್", "ಎಪ್ರಿಲ್", "ಮೆ", "ಜೂನ್", "ಜುಲೈ", "ಆಗಸ್ಟ್", "ಸಪ್ಟೆಂಬರ್", "ಅಕ್ಟೋಬರ್", "ನವೆಂಬರ್", "ಡಿಸೆಂಬರ್"},
		days:       [7]string{"ರವಿವಾರ", "ಸೋಮವಾರ", "ಮಂಗಳವಾರ", "ಬುಧವಾರ", "ಗುರುವಾರ", "ಶುಕ್ರವಾರ", "ಶನಿವಾರ"},
		abbrDays:   [7]string{"ರ.", "ಸೋ.", "ಮಂ.", "ಬು.", "ಗು.", "ಶು.", "ಶನಿ."},
		am:         "ಪೂರ್ವಾಹ್ನ", pm: "ಅಪರಾಹ್ನ",
	}
	namesMarathi = dateNames{
		months:     [12]string{"जानेवारी", "फेब्रुवारी", "मार्च", "एप्रिल", "मे", "जून", "जुलै", "ऑगस्ट", "सप्टेंबर", "ऑक्टोबर", "नोव्हेंबर", "डिसेंबर"},
		abbrMonths: [12]string{"जाने.", "फेब्रु.", "मार्च", "एप्रिल", "मे", "जून", "जुलै", "ऑगस्ट", "सप्टें.", "ऑक्टो.", "नोव्हें.", "डिसें."},
		days:       [7]string{"रविवार", "सोमवार", "मंगळवार", "बुधवार", "गुरुवार", "शुक्रवार", "शनिवार"},
		abbrDays:   [7]string{"रवि.", "सोम.", "मंगळ.", "बुध.", "गुरु.", "शुक्र.", "शनि."},
		am:         "म.पू.", pm: "म.नं.",
	}
	namesSanskrit = dateNames{
		months:     [12]string{"जनवरी", "फरवरी", "मार्च", "अप्रैल", "मई", "जून", "जुलाई", "अगस्त", "सितम्बर", "अक्तूबर", "नवम्बर", "दिसम्बर"},
		abbrMonths: [12]string{"जनवरी", "फरवरी", "मार्च", "अप्रैल", "मई", "जून", "जुलाई", "अगस्त", "सितम्बर", "अक्तूबर", "नवम्बर", "दिसम्बर"},
		days:       [7]string{"रविवासरः", "सोमवासरः", "मङ्गलवासरः", "बुधवासरः", "गुरुवासरः", "शुक्रवासरः", "शनिवासरः"},
		abbrDays:   [7]string{"रविवासरः", "सोमवासरः", "मङ्गलवासरः", "बुधवासरः", "गुरुवासरः", "शुक्रवासरः", "शनिवासरः"},
		am:         "पूर्वाह्न", pm: "अपराह्न",
	}
	namesMongolian = dateNames{
		months:     [12]string{"1\u00a0дүгээр\u00a0сар", "2\u00a0дугаар\u00a0сар", "3\u00a0дугаар\u00a0сар", "4\u00a0дүгээр\u00a0сар", "5\u00a0дугаар\u00a0сар", "6\u00a0дугаар\u00a0сар", "7\u00a0дугаар\u00a0сар", "8\u00a0дугаар\u00a0сар", "9\u00a0дүгээр\u00a0сар", "10\u00a0дугаар\u00a0сар", "11\u00a0дүгээр\u00a0сар", "12\u00a0дугаар\u00a0сар"},
		abbrMonths: [12]string{"I", "II", "III", "IV", "V", "VI", "VII", "VШ", "IX", "X", "XI", "XII"},
		days:       [7]string{"Ням", "Даваа", "Мягмар", "Лхагва", "Пүрэв", "Баасан", "Бямба"},
		abbrDays:   [7]string{"Ня", "Да", "Мя", "Лх", "Пү", "Ба", "Бя"},
	}
	namesWelsh = dateNames{
		months:     [12]string{"Ionawr", "Chwefror", "Mawrth", "Ebrill", "Mai", "Mehefin", "Gorffennaf", "Awst", "Medi", "Hydref", "Tachwedd", "Rhagfyr"},
		abbrMonths: [12]string{"Ion", "Chw", "Maw", "Ebr", "Mai", "Meh", "Gor", "Aws", "Med", "Hyd", "Tch", "Rhg"},
		days:       [7]string{"Dydd Sul", "Dydd Llun", "Dydd Mawrth", "Dydd Mercher", "Dydd Iau", "Dydd Gwener", "Dydd Sadwrn"},
		abbrDays:   [7]string{"Sul", "Lln", "Maw", "Mer", "Iau", "Gwe", "Sad"},
		am:         "yb", pm: "yp",
	}
	namesGalician = dateNames{
		months:     [12]string{"xaneiro", "febreiro", "marzo", "abril", "maio", "xuño", "xullo", "agosto", "setembro", "outubro", "novembro", "decembro"},
		abbrMonths: [12]string{"xan", "feb", "mar", "abr", "maio", "xuñ", "xull", "ago", "set", "out", "nov", "dec"},
		days:       [7]string{"domingo", "luns", "martes", "mércores", "xoves", "venres", "sábado"},
		abbrDays:   [7]string{"dom", "luns", "mar", "mér", "xov", "ven", "sab"},
		am:         "a.m.", pm: "p.m.",
	}
	namesKonkani = dateNames{
		months:     [12]string{"जानेवारी", "फेब्रुवारी", "मार्च", "एप्रिल", "मे", "जून", "जुलै", "ऑगस्ट", "सप्टेंबर", "ऑक्टोबर", "नोवेम्बर", "डिसेंबर"},
		abbrMonths: [12]string{"जानेवारी", "फेब्रुवारी", "मार्च", "एप्रिल", "मे", "जून", "जुलै", "ऑगस्ट", "सप्टेंबर", "ऑक्टोबर", "नोवेम्बर", "डिसेंबर"},
		days:       [7]string{"आयतार", "सोमार", "मंगळार", "बुधवार", "बिरेस्तार", "सुक्रार", "शेनवार"},
		abbrDays:   [7]string{"आय.", "सोम.", "मंगळ.", "बुध.", "बिरे.", "सुक्र.", "शेन."},
		am:         "म.पू.", pm: "म.नं.",
	}
	namesSyriac = dateNames{
		months:     [12]string{"ܟܢܘܢ\u00a0ܐܚܪܝ", "ܫܒܛ", "ܐܕܪ", "ܢܝܣܢ", "ܐܝܪ", "ܚܙܝܪܢ", "ܬܡܘܙ", "ܐܒ", "ܐܝܠܘܠ", "ܬܫܪܝ\u00a0ܩܕܝܡ", "ܬܫܪܝ\u00a0ܐܚܪܝ", "ܟܢܘܢ\u00a0ܩܕܝܡ"},
		abbrMonths: [12]string{"\u070fܟܢ\u00a0\u070fܒ", "ܫܒܛ", "ܐܕܪ", "ܢܝܣܢ", "ܐܝܪ", "ܚܙܝܪܢ", "ܬܡܘܙ", "ܐܒ", "ܐܝܠܘܠ", "\u070fܬܫ\u00a0\u070fܐ", "\u070fܬܫ\u00a0\u070fܒ", "\u070fܟܢ\u00a0\u070fܐ"},
		days:       [7]string{"ܚܕ\u00a0ܒܫܒܐ", "ܬܪܝܢ\u00a0ܒܫܒܐ", "ܬܠܬܐ\u00a0ܒܫܒܐ", "ܐܪܒܥܐ\u00a0ܒܫܒܐ", "ܚܡܫܐ\u00a0ܒܫܒܐ", "ܥܪܘܒܬܐ", "ܫܒܬܐ"},
		abbrDays:   [7]string{"\u070fܐ\u00a0\u070fܒܫ", "\u070fܒ\u00a0\u070fܒܫ", "\u070fܓ\u00a0\u070fܒܫ", "\u070fܕ\u00a0\u070fܒܫ", "\u070fܗ\u00a0\u070fܒܫ", "\u070fܥܪܘܒ", "\u070fܫܒ"},
		am:         "ܩ.ܛ", pm: "ܒ.ܛ",
	}
	namesSinhala = dateNames{
		months:     [12]string{"ජනවාරි", "පෙබරවාරි", "මාර්තු", "අප්රේල්", "මැයි", "ජූනි", "ජූලි", "අගෝස්තු", "සැප්තැම්බර්", "ඔක්තෝබර්", "නොවැම්බර්", "දෙසැම්බර්"},
		abbrMonths: [12]string{"ජන.", "පෙබ.", "මාර්තු", "අප්රේල්", "මැයි", "ජූනි", "ජූලි", "අගෝ.", "සැප්.", "ඔක්.", "නොවැ.", "දෙසැ."},
		days:       [7]string{"ඉරිදා", "සඳුදා", "අඟහරුවාදා", "බදාදා", "බ්\u200dරහස්පතින්දා", "සිකුරාදා", "සෙනසුරාදා"},
		abbrDays:   [7]string{"ඉ", "ස", "අ", "බ", "බ්ර", "සි", "සෙ"},
		am:         "උදේ", pm: "හවස",
	}
	namesNepali = dateNames{
		months:     [12]string{"जनवरी", "फेब्रुअरी", "मार्च", "अप्रिल", "मे", "जून", "जुलाई", "अगस्त", "सेप्टेम्बर", "अक्टोबर", "नोभेम्बर", "डिसेम्बर"},
		abbrMonths: [12]string{"जन", "फेब", "मार्च", "अप्रिल", "मे", "जून", "जुलाई", "अग", "सेप्ट", "अक्ट", "नोभ", "डिस"},
		days:       [7]string{"आइतवार", "सोमवार", "मङ्गलवार", "बुधवार", "बिहीवार", "शुक्रवार", "शनिवार"},
		abbrDays:   [7]string{"आइत", "सोम", "मङ्गल", "बुध", "बिही", "शुक्र", "शनि"},
		am:         "पूर्वाह्न", pm: "अपराह्न",
	}
	namesDivehi = dateNames{
		months:     [12]string{"ޖެނުއަރީ", "ފެބުރުއަރީ", "މާޗް", "އެޕްރިލް", "މޭއި", "ޖޫން", "ޖޫލާއި", "އޯގަސްޓް", "ސެޕްޓެމްބަރު", "އޮކްޓޯބަރު", "ނޮވެމްބަރު", "ޑިސެމްބަރު"},
		abbrMonths: [12]string{"ޖެނުއަރީ", "ފެބުރުއަރީ", "މާޗް", "އެޕްރިލް", "މޭއި", "ޖޫން", "ޖޫލާއި", "އޯގަސްޓް", "ސެޕްޓެމްބަރު", "އޮކްޓޯބަރު", "ނޮވެމްބަރު", "ޑިސެމްބަރު"},
		days:       [7]string{"އާދީއްތަދުވަސް", "ހޯމަދުވަސް", "އަންގާރަދުވަސް", "ބުދަދުވަސް", "ބުރާސްފަތިދުވަސް", "ހުކުރުދުވަސް", "ހޮނިހިރުދުވަސް"},
		abbrDays:   [7]string{"އާދީއްތަ", "ހޯމަ", "އަންގާރަ", "ބުދަ", "ބުރާސްފަތި", "ހުކުރު", "ހޮނިހިރު"},
		am:         "މކ", pm: "މފ",
	}
	namesBreton = dateNames{
		months:     [12]string{"Genver", "C'hwevrer", "Meurzh", "Ebrel", "Mae", "Mezheven", "Gouere", "Eost", "Gwengolo", "Here", "Du", "Kerzu"},
		abbrMonths: [12]string{"Gen", "C'h", "Meu", "Ebr", "Mae", "Mez", "Gou", "Eos", "Gwe", "Her", "Du", "Ker"},
		days:       [7]string{"Sul", "Lun", "Meurzh", "Merc'her", "Yaou", "Gwener", "Sadorn"},
		abbrDays:   [7]string{"Sul", "Lun", "Meu", "Mer", "Yao", "Gwe", "Sad"},
	}
	namesScotsGaelic = dateNames{
		months:     [12]string{"Am Faoilteach", "An Gearann", "Am Màrt", "An Giblean", "A'Mhàigh", "An t-Og Mhìos", "An t-luchar", "An Lùnasdal", "An t-Sultain", "An Damhair", "An t-Samhain", "An Dùbhlachd"},
		abbrMonths: [12]string{"Fao", "Gea", "Màr", "Gib", "Mhà", "OgM", "Luc", "Lùn", "Sul", "Dam", "Sam", "Dùb"},
		days:       [7]string{"Didòmhnaich", "Diluain", "Dimàirt", "Diciadain", "Diardaoin", "Dihaoine", "Disathairne"},
		abbrDays:   [7]string{"Didò", "Dilu", "Dimà", "Dica", "Diar", "Diha", "Disa"},
		am:         "AM", pm: "PM",
	}
	namesArabicIraq = dateNames{
		months:     [12]string{"كانون\u00a0الثاني", "شباط", "آذار", "نيسان", "أيار", "حزيران", "تموز", "آب", "أيلول", "تشرين\u00a0الأول", "تشرين\u00a0الثاني", "كانون\u00a0الأول"},
		abbrMonths: [12]string{"كانون\u00a0الثاني", "شباط", "آذار", "نيسان", "أيار", "حزيران", "تموز", "آب", "أيلول", "تشرين\u00a0الأول", "تشرين\u00a0الثاني", "كانون\u00a0الأول"},
		days:       [7]string{"الاحد", "الاثنين", "الثلاثاء", "الاربعاء", "الخميس", "الجمعة", "السبت"},
		abbrDays:   [7]string{"الاحد", "الاثنين", "الثلاثاء", "الاربعاء", "الخميس", "الجمعة", "السبت"},
		am:         "ص", pm: "م",
	}
	namesSpanishMexico = dateNames{
		months:     [12]string{"Enero", "Febrero", "Marzo", "Abril", "Mayo", "Junio", "Julio", "Agosto", "Septiembre", "Octubre", "Noviembre", "Diciembre"},
		abbrMonths: [12]string{"Ene", "Feb", "Mar", "Abr", "May", "Jun", "Jul", "Ago", "Sep", "Oct", "Nov", "Dic"},
		days:       [7]string{"Domingo", "Lunes", "Martes", "Miércoles", "Jueves", "Viernes", "Sábado"},
		abbrDays:   [7]string{"Dom", "Lun", "Mar", "Mié", "Jue", "Vie", "Sáb"},
		am:         "a.m.", pm: "p.m.",
	}
	namesItalianSwitzerland = dateNames{
		months:     [12]string{"gennaio", "febbraio", "marzo", "aprile", "maggio", "giugno", "luglio", "agosto", "settembre", "ottobre", "novembre", "dicembre"},
		abbrMonths: [12]string{"gen", "feb", "mar", "apr", "mag", "gio", "lug", "ago", "set", "ott", "nov", "dic"},
		days:       [7]string{"domenica", "lunedì", "martedì", "mercoledì", "giovedì", "venerdì", "sabato"},
		abbrDays:   [7]string{"dom", "lun", "mar", "mer", "gio", "ven", "sab"},
	}
	namesNorwegianNynorsk = dateNames{
		months:     [12]string{"januar", "februar", "mars", "april", "mai", "juni", "juli", "august", "september", "oktober", "november", "desember"},
		abbrMonths: [12]string{"jan", "feb", "mar", "apr", "mai", "jun", "jul", "aug", "sep", "okt", "nov", "des"},
		days:       [7]string{"sundag", "måndag", "tysdag", "onsdag", "torsdag", "fredag", "laurdag"},
		abbrDays:   [7]string{"su", "må", "ty", "on", "to", "fr", "la"},
	}
	namesPortuguesePortugal = dateNames{
		months:     [12]string{"Janeiro", "Fevereiro", "Março", "Abril", "Maio", "Junho", "Julho", "Agosto", "Setembro", "Outubro", "Novembro", "Dezembro"},
		abbrMonths: [12]string{"Jan", "Fev", "Mar", "Abr", "Mai", "Jun", "Jul", "Ago", "Set", "Out", "Nov", "Dez"},
		days:       [7]string{"domingo", "segunda-feira", "terça-feira", "quarta-feira", "quinta-feira", "sexta-feira", "sábado"},
		abbrDays:   [7]string{"dom", "seg", "ter", "qua", "qui", "sex", "sáb"},
	}
	namesSerbian = dateNames{
		months:     [12]string{"januar", "februar", "mart", "april", "maj", "jun", "jul", "avgust", "septembar", "oktobar", "novembar", "decembar"},
		abbrMonths: [12]string{"jan", "feb", "mar", "apr", "maj", "jun", "jul", "avg", "sep", "okt", "nov", "dec"},
		days:       [7]string{"nedelja", "ponedeljak", "utorak", "sreda", "četvrtak", "petak", "subota"},
		abbrDays:   [7]string{"ned", "pon", "uto", "sre", "čet", "pet", "sub"},
	}
	namesAzeriCyrillic = dateNames{
		months:     [12]string{"Јанвар", "Феврал", "Март", "Апрел", "Мај", "Ијун", "Ијул", "Август", "Сентјабр", "Октјабр", "Нојабр", "Декабр"},
		abbrMonths: [12]string{"Јан", "Фев", "Мар", "Апр", "Мај", "Ијун", "Ијул", "Авг", "Сен", "Окт", "Ноя", "Дек"},
		days:       [7]string{"Базар", "Базар\u00a0ертәси", "Чәршәнбә\u00a0ахшамы", "Чәршәнбә", "Ҹүмә\u00a0ахшамы", "Ҹүмә", "Шәнбә"},
		abbrDays:   [7]string{"Б", "Бе", "Ча", "Ч", "Ҹа", "Ҹ", "Ш"},
	}
	namesIrish = dateNames{
		months:     [12]string{"Eanáir", "Feabhra", "Márta", "Aibreán", "Mí na Bealtaine", "Meitheamh", "Iúil", "Lúnasa", "Meán Fómhair", "Deireadh Fómhair", "Mí na Samhna", "Mí na Nollag"},
		abbrMonths: [12]string{"Ean", "Fea", "Már", "Aib", "Bea", "Mei", "Iúi", "Lún", "MFó", "DFó", "Sam", "Nol"},
		days:       [7]string{"De Domhnaigh", "Dé Luain", "Dé Máirt", "Dé Céadaoin", "Déardaoin", "Dé hAoine", "Dé Sathairn"},
		abbrDays:   [7]string{"Dom", "Lua", "Mái", "Céa", "Déa", "Aoi", "Sat"},
		am:         "AM", pm: "PM",
	}
	namesUzbekCyrillic = dateNames{
		months:     [12]string{"Январ", "Феврал", "Март", "Апрел", "Май", "Июн", "Июл", "Август", "Сентябр", "Октябр", "Ноябр", "Декабр"},
		abbrMonths: [12]string{"Янв", "Фев", "Мар", "Апр", "Май", "Июн", "Июл", "Авг", "Сен", "Окт", "Ноя", "Дек"},
		days:       [7]string{"якшанба", "душанба", "сешанба", "чоршанба", "пайшанба", "жума", "шанба"},
		abbrDays:   [7]string{"якш", "дш", "сш", "чш", "пш", "ж", "ш"},
	}
	namesChineseTraditional = dateNames{
		months:     [12]string{"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"},
		abbrMonths: [12]string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"},
		days:       [7]string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"},
		abbrDays:   [7]string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"},
	}
	namesGermanAustria = dateNames{
		months:     [12]string{"Jänner", "Februar", "März", "April", "Mai", "Juni", "Juli", "August", "September", "Oktober", "November", "Dezember"},
		abbrMonths: [12]string{"Jän", "Feb", "Mär", "Apr", "Mai", "Jun", "Jul", "Aug", "Sep", "Okt", "Nov", "Dez"},
		days:       [7]string{"Sonntag", "Montag", "Dienstag", "Mittwoch", "Donnerstag", "Freitag", "Samstag"},
		abbrDays:   [7]string{"So", "Mo", "Di", "Mi", "Do", "Fr", "Sa"},
	}
	namesSerbianCyrillic = dateNames{
		months:     [12]string{"јануар", "фебруар", "март", "април", "мај", "јун", "јул", "август", "септембар", "октобар", "новембар", "децембар"},
		abbrMonths: [12]string{"јан", "феб", "мар", "апр", "мај", "јун", "јул", "авг", "сеп", "окт", "нов", "дец"},
		days:       [7]string{"недеља", "понедељак", "уторак", "среда", "четвртак", "петак", "субота"},
		abbrDays:   [7]string{"нед", "пон", "уто", "сре", "чет", "пет", "суб"},
	}
	namesChineseSimplified = dateNames{
		months:     [12]string{"一月", "二月", "三月", "四月", "五月", "六月", "七月", "八月", "九月", "十月", "十一月", "十二月"},
		abbrMonths: [12]string{"一月", "二月", "三月", "四月", "五月", "六月", "七月", "八月", "九月", "十月", "十一月", "十二月"},
		days:       [7]string{"星期日", "星期一", "星期二", "星期三", "星期四", "星期五", "星期六"},
		abbrDays:   [7]string{"星期日", "星期一", "星期二", "星期三", "星期四", "星期五", "星期六"},
		am:         "AM", pm: "PM",
	}
	namesArabicAlgeria = dateNames{
		months:     [12]string{"جانفييه", "فيفرييه", "مارس", "أفريل", "مي", "جوان", "جوييه", "أوت", "سبتمبر", "اكتوبر", "نوفمبر", "ديسمبر"},
		abbrMonths: [12]string{"جانفييه", "فيفرييه", "مارس", "أفريل", "مي", "جوان", "جوييه", "أوت", "سبتمبر", "اكتوبر", "نوفمبر", "ديسمبر"},
		days:       [7]string{"الاحد", "الاثنين", "الثلاثاء", "الاربعاء", "الخميس", "الجمعة", "السبت"},
		abbrDays:   [7]string{"الاحد", "الاثنين", "الثلاثاء", "الاربعاء", "الخميس", "الجمعة", "السبت"},
		am:         "ص", pm: "م",
	}
	namesChineseTraditionalMacauSAR = dateNames{
		months:     [12]string{"一月", "二月", "三月", "四月", "五月", "六月", "七月", "八月", "九月", "十月", "十一月", "十二月"},
		abbrMonths: [12]string{"一月", "二月", "三月", "四月", "五月", "六月", "七月", "八月", "九月", "十月", "十一月", "十二月"},
		days:       [7]string{"星期日", "星期一", "星期二", "星期三", "星期四", "星期五", "星期六"},
		abbrDays:   [7]string{"星期日", "星期一", "星期二", "星期三", "星期四", "星期五", "星期六"},
	}
	namesEnglishNewZealand = dateNames{
		months:     [12]string{"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"},
		abbrMonths: [12]string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"},
		days:       [7]string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"},
		abbrDays:   [7]string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"},
		am:         "a.m.", pm: "p.m.",
	}
	namesArabicMorocco = dateNames{
		months:     [12]string{"جانفييه", "فيفرييه", "مارس", "أفريل", "ماي", "جوان", "جوييه", "أووت", "سبتامبر", "أكتوبر", "نوفمبر", "ديسمبر"},
		abbrMonths: [12]string{"جانفييه", "فيفرييه", "مارس", "أفريل", "ماي", "جوان", "جوييه", "أووت", "سبتامبر", "أكتوبر", "نوفمبر", "ديسمبر"},
		days:       [7]string{"الاحد", "الاثنين", "الثلاثاء", "الاربعاء", "الخميس", "الجمعة", "السبت"},
		abbrDays:   [7]string{"الاحد", "الاثنين", "الثلاثاء", "الاربعاء", "الخميس", "الجمعة", "السبت"},
		am:         "ص", pm: "م",
	}
	namesArabicTunisia = dateNames{
		months:     [12]string{"جانفي", "فيفري", "مارس", "افريل", "ماي", "جوان", "جويلية", "ابت", "سبتمبر", "اكتوبر", "نوفمبر", "ديسمبر"},
		abbrMonths: [12]string{"جانفي", "فيفري", "مارس", "افريل", "ماي", "جوان", "جويلية", "ابت", "سبتمبر", "اكتوبر", "نوفمبر", "ديسمبر"},
		days:       [7]string{"الاحد", "الاثنين", "الثلاثاء", "الاربعاء", "الخميس", "الجمعة", "السبت"},
		abbrDays:   [7]string{"الاحد", "الاثنين", "الثلاثاء", "الاربعاء", "الخميس", "الجمعة", "السبت"},
		am:         "ص", pm: "م",
	}
	namesSerbianLatin = dateNames{
		months:     [12]string{"januar", "februar", "mart", "april", "maj", "jun", "jul", "avgust", "septembar", "oktobar", "novembar", "decembar"},
		abbrMonths: [12]string{"jan", "feb", "mar", "apr", "maj", "jun", "jul", "avg", "sep", "okt", "nov", "dec"},
		days:       [7]string{"nedelja", "ponedeljak", "utorak", "sreda", "četvrtak", "petak", "subota"},
		abbrDays:   [7]string{"ned", "pon", "uto", "sre", "čet", "pet", "sub"},
		am:         "pre podne", pm: "po podne",
	}
	namesSpanishEcuador = dateNames{
		months:     [12]string{"Enero", "Febrero", "Marzo", "Abril", "Mayo", "Junio", "Julio", "Agosto", "Septiembre", "Octubre", "Noviembre", "Diciembre"},
		abbrMonths: [12]string{"Ene", "Feb", "Mar", "Abr", "May", "Jun", "Jul", "Ago", "Sep", "Oct", "Nov", "Dic"},
		days:       [7]string{"Domingo", "Lunes", "Martes", "Miércoles", "Jueves", "Viernes", "Sábado"},
		abbrDays:   [7]string{"Dom", "Lun", "Mar", "Mié", "Jue", "Vie", "Sáb"},
	}
)

// locales holds the dates of each language, by its Windows language ID.
var locales = map[uint16]localeData{
	0x0401: {&namesArabic, "", "hh:mm:ss AM/PM"},                                    // Arabic, Saudi Arabia
	0x0402: {&namesBulgarian, "dd mmmm yyyy г.", "hh:mm:ss"},                        // Bulgarian, Bulgaria
	0x0403: {&namesCatalan, "dddd, d / mmmm / yyyy", "hh:mm:ss"},                    // Catalan, Spain
	0x0404: {&namesChinese, "yyyy年m月d日", "AM/PM hh:mm:ss"},                          // Chinese (Traditional), Taiwan
	0x0405: {&namesCzech, "d. mmmm yyyy", "h:mm:ss"},                                // Czech, Czech Republic
	0x0406: {&namesDanish, "d. mmmm yyyy", "hh:mm:ss"},                              // Danish, Denmark
	0x0407: {&namesGerman, "dddd, d. mmmm yyyy", "hh:mm:ss"},                        // German, Germany
	0x0408: {&namesGreek, "dddd, d mmmm yyyy", "h:mm:ss AM/PM"},                     // Greek, Greece
	0x0409: {&namesEnglish, "dddd, mmmm dd, yyyy", "h:mm:ss AM/PM"},                 // English, United States
	0x040A: {&namesSpanish, `dddd, dd" de "mmmm" de "yyyy`, "h:mm:ss"},              // Spanish, Spain
	0x040B: {&namesFinnish, `d. mmmm"ta "yyyy`, "h:mm:ss"},                          // Finnish, Finland
	0x040C: {&namesFrench, "dddd d mmmm yyyy", "hh:mm:ss"},                          // French, France
	0x040D: {&namesHebrew, "dddd ה־dd בmmmm yyyy", "hh:mm:ss"},                      // Hebrew, Israel
	0x040E: {&namesHungarian, "yyyy. mmmm d.", "h:mm:ss"},                           // Hungarian, Hungary
	0x040F: {&namesIcelandic, "d. mmmm yyyy", "hh:mm:ss"},                           // Icelandic, Iceland
	0x0410: {&namesItalian, "dddd d mmmm yyyy", "h.mm.ss"},                          // Italian, Italy
	0x0411: {&namesJapanese, "yyyy年m月d日", "h:mm:ss"},                                // Japanese, Japan
	0x0412: {&namesKorean, "yyyy년 m월 d일 dddd", "AM/PM h:mm:ss"},                     // Korean, Korea
	0x0413: {&namesDutch, "dddd d mmmm yyyy", "h:mm:ss"},                            // Dutch, Netherlands
	0x0414: {&namesNorwegian, "d. mmmm yyyy", "hh:mm:ss"},                           // Norwegian (Bokmål), Norway
	0x0415: {&namesPolish, "d mmmm yyyy", "hh:mm:ss"},                               // Polish, Poland
	0x0416: {&namesPortuguese, `dddd, d" de "mmmm" de "yyyy`, "hh:mm:ss"},           // Portuguese, Brazil
	0x0417: {&namesRomansh, "dddd, d mmmm yyyy", "hh:mm:ss"},                        // Romansh, Switzerland
	0x0418: {&namesRomanian, "d mmmm yyyy", "hh:mm:ss"},                             // Romanian, Romania
	0x0419: {&namesRussian, "d mmmm yyyy г.", "h:mm:ss"},                            // Russian, Russia
	0x041A: {&namesCroatian, "d. mmmm yyyy", "h:mm:ss"},                             // Croatian, Croatia
	0x041B: {&namesSlovak, "d. mmmm yyyy", "h:mm:ss"},                               // Slovak, Slovakia
	0x041C: {&namesAlbanian, "yyyy-mm-dd", "h:mm:ss.AM/PM"},                         // Albanian, Albania
	0x041D: {&namesSwedish, `"den "d mmmm yyyy`, "hh:mm:ss"},                        // Swedish, Sweden
	0x041E: {&namesThai, "d mmmm bbbb", "h:mm:ss"},                                  // Thai, Thailand
	0x041F: {&namesTurkish, "dd mmmm yyyy dddd", "hh:mm:ss"},                        // Turkish, Turkey
	0x0420: {&namesUrdu, "dd mmmm, yyyy", "h:mm:ss AM/PM"},                          // Urdu, Islamic Republic of Pakistan
	0x0421: {&namesIndonesian, "dd mmmm yyyy", "h:mm:ss"},                           // Indonesian, Indonesia
	0x0422: {&namesUkrainian, "d mmmm yyyy р.", "h:mm:ss"},                          // Ukrainian, Ukraine
	0x0423: {&namesBelarusian, "d mmmm yyyy", "h:mm:ss"},                            // Belarusian, Belarus
	0x0424: {&namesSlovenian, "d. mmmm yyyy", "h:mm:ss"},                            // Slovenian, Slovenia
	0x0425: {&namesEstonian, `d. mmmm yyyy". a."`, "h:mm:ss"},                       // Estonian, Estonia
	0x0426: {&namesLatvian, `dddd, yyyy". gada "d. mmmm`, "h:mm:ss"},                // Latvian, Latvia
	0x0427: {&namesLithuanian, `yyyy" m. "mmmm d" d."`, "hh:mm:ss"},                 // Lithuanian, Lithuania
	0x0429: {&namesPersian, "yyyy/mm/dd", "hh:mm:ss AM/PM"},                         // Persian, Iran
	0x042A: {&namesVietnamese, "dd mmmm yyyy", "h:mm:ss AM/PM"},                     // Vietnamese, Viet Nam
	0x042B: {&namesArmenian, "d mmmm, yyyy", "h:mm:ss"},                             // Armenian, Armenia
	0x042C: {&namesAzeri, "d mmmm yyyy", "h:mm:ss"},                                 // Azeri (Latin), Azerbaijan
	0x042D: {&namesBasque, `dddd, yyyy".eko "mmmm"k "d`, "hh:mm:ss"},                // Basque, Spain
	0x042F: {&namesFYROMacedonian, "dddd, dd mmmm yyyy", "hh:mm:ss"},                // FYRO Macedonian, Former Yugoslav Republic of Macedonia
	0x0436: {&namesAfrikaans, "dd mmmm yyyy", "hh:mm:ss AM/PM"},                     // Afrikaans, South Africa
	0x0437: {&namesGeorgian, "yyyy წლის dd mm, dddd", "h:mm:ss"},                    // Georgian, Georgia
	0x0438: {&namesFaeroese, "d. mmmm yyyy", "hh.mm.ss"},                            // Faeroese, Faeroe Islands
	0x0439: {&namesHindi, "dd mmmm yyyy", "hh:mm:ss"},                               // Hindi, India
	0x043E: {&namesMalay, "dd mmmm yyyy", "h:mm:ss"},                                // Malay, Malaysia
	0x043F: {&namesKazakh, "d mmmm yyyy ж.", "h:mm:ss"},                             // Kazakh, Kazakhstan
	0x0440: {&namesKyrgyz, "d-mmmm yyyy-ж.", "h:mm:ss"},                             // Kyrgyz, Kyrgyzstan
	0x0441: {&namesEnglish, "dddd, mmmm dd, yyyy", "h:mm:ss AM/PM"},                 // Swahili, Kenya
	0x0443: {&namesUzbek, `yyyy" yil "d-mmmm`, "hh:mm:ss"},                          // Uzbek (Latin), Uzbekistan
	0x0444: {&namesTatar, "d mmmm yyyy", "h:mm:ss"},                                 // Tatar, Tatarstan
	0x0445: {&namesBangla, "dd mmmm yyyy", "hh.mm.ss"},                              // Bangla, India
	0x0446: {&namesPunjabi, "dd mmmm yyyy dddd", "AM/PM hh:mm:ss"},                  // Punjabi, India
	0x0447: {&namesGujarati, "dd mmmm yyyy", "hh:mm:ss"},                            // Gujarati, India
	0x0449: {&namesTamil, "dd mmmm yyyy", "hh:mm:ss"},                               // Tamil, India
	0x044A: {&namesTelugu, "dd mmmm yyyy", "hh:mm:ss"},                              // Telugu, India
	0x044B: {&namesKannada, "dd mmmm yyyy", "hh:mm:ss"},                             // Kannada, India
	0x044E: {&namesMarathi, "dd mmmm yyyy", "hh:mm:ss"},                             // Marathi, India
	0x044F: {&namesSanskrit, "dd mmmm yyyy dddd", "hh:mm:ss"},                       // Sanskrit, India
	0x0450: {&namesMongolian, "yyyy оны mmmm d", "h:mm:ss"},                         // Mongolian, Mongolia
	0x0452: {&namesWelsh, "dd mmmm yyyy", "hh:mm:ss"},                               // Welsh, Wales
	0x0456: {&namesGalician, `dddd, dd" de "mmmm" de "yyyy`, "h:mm:ss"},             // Galician, Spain
	0x0457: {&namesKonkani, "dd mmmm yyyy", "hh:mm:ss"},                             // Konkani, India
	0x045A: {&namesSyriac, "dd mmmm, yyyy", "hh:mm:ss AM/PM"},                       // Syriac, Syria
	0x045B: {&namesSinhala, "yyyy mmmm dd", "h.mm:ss"},                              // Sinhala, Sri Lanka
	0x0461: {&namesNepali, "dddd, mmmm dd, yyyy", "h:mm:ss AM/PM"},                  // Nepali, Nepal
	0x0465: {&namesDivehi, "", "hh:mm"},                                             // Divehi, Maldives
	0x047E: {&namesBreton, "dddd d mmmm yyyy", "hh:mm:ss"},                          // Breton, France
	0x0491: {&namesScotsGaelic, "dd mmmm yyyy", "hh:mm:ss"},                         // Scots Gaelic, United Kingdom
	0x0801: {&namesArabicIraq, "dd mmmm, yyyy", "hh:mm:ss AM/PM"},                   // Arabic, Iraq
	0x0804: {&namesChinese, "yyyy年m月d日", "h:mm:ss"},                                 // Chinese (Simplified), People's Republic of China
	0x0807: {&namesGerman, "dddd, d. mmmm yyyy", "hh:mm:ss"},                        // German, Switzerland
	0x0809: {&namesEnglish, "dd mmmm yyyy", "hh:mm:ss"},                             // English, United Kingdom
	0x080A: {&namesSpanishMexico, `dddd, dd" de "mmmm" de "yyyy`, "hh:mm:ss AM/PM"}, // Spanish, Mexico
	0x080C: {&namesFrench, "dddd d mmmm yyyy", "h:mm:ss"},                           // French, Belgium
	0x0810: {&namesItalianSwitzerland, "dddd, d. mmmm yyyy", "hh:mm:ss"},            // Italian, Switzerland
	0x0813: {&namesDutch, "dddd d mmmm yyyy", "h:mm:ss"},                            // Dutch, Belgium
	0x0814: {&namesNorwegianNynorsk, "d. mmmm yyyy", "hh:mm:ss"},                    // Norwegian (Nynorsk), Norway
	0x0816: {&namesPortuguesePortugal, `dddd, d" de "mmmm" de "yyyy`, "h:mm:ss"},    // Portuguese, Portugal
	0x081A: {&namesSerbian, "d. mmmm yyyy", "h:mm:ss"},                              // Serbian (Latin), Serbia and Montenegro (Former)
	0x081D: {&namesSwedish, `"den "d mmmm yyyy`, "hh:mm:ss"},                        // Swedish, Finland
	0x082C: {&namesAzeriCyrillic, "d mmmm yyyy", "h:mm:ss"},                         // Azeri (Cyrillic), Azerbaijan
	0x083C: {&namesIrish, "dddd, mmmm dd, yyyy", "h:mm:ss AM/PM"},                   // Irish, Ireland
	0x083E: {&namesMalay, "dd mmmm yyyy", "h:mm:ss"},                                // Malay, Brunei Darussalam
	0x0843: {&namesUzbekCyrillic, "yyyy йил d-mmmm", "hh:mm:ss"},                    // Uzbek (Cyrillic), Uzbekistan
	0x0C01: {&namesArabic, "dd mmmm, yyyy", "hh:mm:ss AM/PM"},                       // Arabic, Egypt
	0x0C04: {&namesChineseTraditional, "yyyy年m月d日", "h:mm:ss"},                      // Chinese (Traditional), Hong Kong S.A.R.
	0x0C07: {&namesGermanAustria, "dddd, dd. mmmm yyyy", "hh:mm:ss"},                // German, Austria
	0x0C09: {&namesEnglish, "dddd, d mmmm yyyy", "h:mm:ss AM/PM"},                   // English, Australia
	0x0C0A: {&namesSpanish, `dddd, dd" de "mmmm" de "yyyy`, "h:mm:ss"},              // Spanish, Spain
	0x0C0C: {&namesFrench, "d mmmm, yyyy", "hh:mm:ss"},                              // French, Canada
	0x0C13: {&namesDutch, "dddd d mmmm yyyy", "h:mm:ss"},                            // Dutch, Suriname
	0x0C1A: {&namesSerbianCyrillic, "d. mmmm yyyy", "h:mm:ss"},                      // Serbian (Cyrillic), Serbia
	0x1001: {&namesArabic, "dd mmmm, yyyy", "hh:mm:ss AM/PM"},                       // Arabic, Libya
	0x1004: {&namesChineseSimplified, "yyyy年m月d日", "AM/PM h:mm:ss"},                 // Chinese (Simplified), Singapore
	0x1007: {&namesGerman, "dddd, d. mmmm yyyy", "hh:mm:ss"},                        // German, Luxembourg
	0x1009: {&namesEnglish, "mmmm d, yyyy", "h:mm:ss AM/PM"},                        // English, Canada
	0x100A: {&namesSpanishMexico, `dddd, dd" de "mmmm" de "yyyy`, "hh:mm:ss AM/PM"}, // Spanish, Guatemala
	0x100C: {&namesFrench, "dddd, d. mmmm yyyy", "hh:mm:ss"},                        // French, Switzerland
	0x1401: {&namesArabicAlgeria, "dd mmmm, yyyy", "h:mm:ss"},                       // Arabic, Algeria
	0x1404: {&namesChineseTraditionalMacauSAR, "yyyy年m月d日", "h:mm:ss"},              // Chinese (Traditional), Macau S.A.R.
	0x1407: {&namesGerman, "dddd, d. mmmm yyyy", "hh:mm:ss"},                        // German, Liechtenstein
	0x1409: {&namesEnglishNewZealand, "dddd, d mmmm yyyy", "h:mm:ss AM/PM"},         // English, New Zealand
	0x140A: {&namesSpanishMexico, `dddd, dd" de "mmmm" de "yyyy`, "hh:mm:ss AM/PM"}, // Spanish, Costa Rica
	0x140C: {&namesFrench, "dddd d mmmm yyyy", "hh:mm:ss"},                          // French, Luxembourg
	0x1801: {&namesArabicMorocco, "dd mmmm, yyyy", "h:mm:ss"},                       // Arabic, Morocco
	0x1809: {&namesChineseTraditional, "dd mmmm yyyy", "hh:mm:ss"},                  // English, Ireland
	0x180A: {&namesSpanishMexico, `dddd, dd" de "mmmm" de "yyyy`, "hh:mm:ss AM/PM"}, // Spanish, Panama
	0x180C: {&namesFrench, "dddd d mmmm yyyy", "hh:mm:ss"},                          // French, Principality of Monaco
	0x1C01: {&namesArabicTunisia, "dd mmmm, yyyy", "h:mm:ss"},                       // Arabic, Tunisia
	0x1C09: {&namesEnglish, "dd mmmm yyyy", "hh:mm:ss AM/PM"},                       // English, South Africa
	0x1C0A: {&namesSpanishMexico, `dddd, dd" de "mmmm" de "yyyy`, "hh:mm:ss AM/PM"}, // Spanish, Dominican Republic
	0x2001: {&namesArabic, "dd mmmm, yyyy", "hh:mm:ss AM/PM"},                       // Arabic, Oman
	0x2009: {&namesEnglish, "dddd, mmmm dd, yyyy", "hh:mm:ss AM/PM"},                // English, Jamaica
	0x200A: {&namesSpanishMexico, `dddd, dd" de "mmmm" de "yyyy`, "hh:mm:ss AM/PM"}, // Spanish, Venezuela
	0x2401: {&namesArabic, "dd mmmm, yyyy", "hh:mm:ss AM/PM"},                       // Arabic, Yemen
	0x2409: {&namesEnglish, "dddd, mmmm dd, yyyy", "h:mm:ss AM/PM"},                 // English, Caribbean
	0x240A: {&namesSpanishMexico, `dddd, dd" de "mmmm" de "yyyy`, "hh:mm:ss AM/PM"}, // Spanish, Colombia
	0x241A: {&namesSerbianLatin, "dddd, dd. mmmm yyyy", "h:mm:ss"},                  // Serbian (Latin), Serbia
	0x2801: {&namesArabicIraq, "dd mmmm, yyyy", "hh:mm:ss AM/PM"},                   // Arabic, Syria
	0x2809: {&namesEnglish, "dddd, dd mmmm yyyy", "hh:mm:ss AM/PM"},                 // English, Belize
	0x280A: {&namesSpanishMexico, `dddd, dd" de "mmmm" de "yyyy`, "hh:mm:ss AM/PM"}, // Spanish, Peru
	0x2C01: {&namesArabicIraq, "dd mmmm, yyyy", "hh:mm:ss AM/PM"},                   // Arabic, Jordan
	0x2C09: {&namesEnglish, "dddd, dd mmmm yyyy", "hh:mm:ss AM/PM"},                 // English, Trinidad and Tobago
	0x2C0A: {&namesSpanishMexico, `dddd, dd" de "mmmm" de "yyyy`, "hh:mm:ss AM/PM"}, // Spanish, Argentina
	0x3001: {&namesArabicIraq, "dd mmmm, yyyy", "hh:mm:ss AM/PM"},                   // Arabic, Lebanon
	0x3009: {&namesEnglish, "dddd, mmmm dd, yyyy", "h:mm:ss AM/PM"},                 // English, Zimbabwe
	0x300A: {&namesSpanishEcuador, `dddd, dd" de "mmmm" de "yyyy`, "h:mm:ss"},       // Spanish, Ecuador
	0x3401: {&namesArabic, "dd mmmm, yyyy", "hh:mm:ss AM/PM"},                       // Arabic, Kuwait
	0x3409: {&namesEnglish, "dddd, mmmm dd, yyyy", "h:mm:ss AM/PM"},                 // English, Republic of the Philippines
	0x340A: {&namesSpanishEcuador, `dddd, dd" de "mmmm" de "yyyy`, "h:mm:ss"},       // Spanish, Chile
	0x3801: {&namesArabic, "dd mmmm, yyyy", "hh:mm:ss AM/PM"},                       // Arabic, U.A.E.
	0x380A: {&namesSpanishMexico, `dddd, dd" de "mmmm" de "yyyy`, "hh:mm:ss AM/PM"}, // Spanish, Uruguay
	0x3C01: {&namesArabic, "dd mmmm, yyyy", "hh:mm:ss AM/PM"},                       // Arabic, Bahrain
	0x3C0A: {&namesSpanishMexico, `dddd, dd" de "mmmm" de "yyyy`, "hh:mm:ss AM/PM"}, // Spanish, Paraguay
	0x4001: {&namesArabic, "dd mmmm, yyyy", "hh:mm:ss AM/PM"},                       // Arabic, Qatar
	0x400A: {&namesSpanishMexico, `dddd, dd" de "mmmm" de "yyyy`, "hh:mm:ss AM/PM"}, // Spanish, Bolivia
	0x440A: {&namesSpanishMexico, `dddd, dd" de "mmmm" de "yyyy`, "hh:mm:ss AM/PM"}, // Spanish, El Salvador
	0x480A: {&namesSpanishMexico, `dddd, dd" de "mmmm" de "yyyy`, "hh:mm:ss AM/PM"}, // Spanish, Honduras
	0x4C0A: {&namesSpanishMexico, `dddd, dd" de "mmmm" de "yyyy`, "hh:mm:ss AM/PM"}, // Spanish, Nicaragua
	0x500A: {&namesSpanishMexico, `dddd, dd" de "mmmm" de "yyyy`, "hh:mm:ss AM/PM"}, // Spanish, Puerto Rico
}
