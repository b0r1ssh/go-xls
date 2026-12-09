package xls

import (
	"math"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

var builtinFormats = map[uint16]string{
	0:  "General",
	1:  "0",
	2:  "0.00",
	3:  "#,##0",
	4:  "#,##0.00",
	9:  "0%",
	10: "0.00%",
	11: "0.00E+00",
	12: "# ?/?",
	13: "# ??/??",
	37: "#,##0 ;(#,##0)",
	38: "#,##0 ;[Red](#,##0)",
	39: "#,##0.00 ;(#,##0.00)",
	40: "#,##0.00 ;[Red](#,##0.00)",
	41: `_(* #,##0_);_(* \(#,##0\);_(* "-"_);_(@_)`,
	42: `_("$"* #,##0_);_("$"* \(#,##0\);_("$"* "-"_);_(@_)`,
	43: `_(* #,##0.00_);_(* \(#,##0.00\);_(* "-"??_);_(@_)`,
	44: `_("$"* #,##0.00_);_("$"* \(#,##0.00\);_("$"* "-"??_);_(@_)`,
	45: "mm:ss",
	46: "[h]:mm:ss",
	47: "mm:ss.0",
	48: "##0.0E+0",
	49: "@",
}

var asianBuiltinFormats = map[locale]map[uint16]string{
	localeChineseSimplified: {
		27: `yyyy"年"m"月"`,
		28: `m"月"d"日"`,
		29: `m"月"d"日"`,
		30: "m-d-yy",
		31: `yyyy"年"m"月"d"日"`,
		32: `h"时"mm"分"`,
		33: `h"时"mm"分"ss"秒"`,
		34: `上午/下午h"时"mm"分"`,
		35: `上午/下午h"时"mm"分"ss"秒"`,
		36: `yyyy"年"m"月"`,
		50: `yyyy"年"m"月"`,
		51: `m"月"d"日"`,
		52: `yyyy"年"m"月"`,
		53: `m"月"d"日"`,
		54: `m"月"d"日"`,
		55: `上午/下午h"时"mm"分"`,
		56: `上午/下午h"时"mm"分"ss"秒"`,
		57: `yyyy"年"m"月"`,
		58: `m"月"d"日"`,
	},
	localeChineseTraditional: {
		27: "[$-404]e/m/d",
		28: `[$-404]e"年"m"月"d"日"`,
		29: `[$-404]e"年"m"月"d"日"`,
		30: "m/d/yy",
		31: `yyyy"年"m"月"d"日"`,
		32: `hh"時"mm"分"`,
		33: `hh"時"mm"分"ss"秒"`,
		34: `上午/下午hh"時"mm"分"`,
		35: `上午/下午hh"時"mm"分"ss"秒"`,
		36: "[$-404]e/m/d",
		50: "[$-404]e/m/d",
		51: `[$-404]e"年"m"月"d"日"`,
		52: `上午/下午hh"時"mm"分"`,
		53: `上午/下午hh"時"mm"分"ss"秒"`,
		54: `[$-404]e"年"m"月"d"日"`,
		55: `上午/下午hh"時"mm"分"`,
		56: `上午/下午hh"時"mm"分"ss"秒"`,
		57: "[$-404]e/m/d",
		58: `[$-404]e"年"m"月"d"日"`,
	},
	localeJapanese: {
		27: "[$-411]ge.m.d",
		28: `[$-411]ggge"年"m"月"d"日"`,
		29: `[$-411]ggge"年"m"月"d"日"`,
		30: "m/d/yy",
		31: `yyyy"年"m"月"d"日"`,
		32: `h"時"mm"分"`,
		33: `h"時"mm"分"ss"秒"`,
		34: `yyyy"年"m"月"`,
		35: `m"月"d"日"`,
		36: "[$-411]ge.m.d",
		50: "[$-411]ge.m.d",
		51: `[$-411]ggge"年"m"月"d"日"`,
		52: `yyyy"年"m"月"`,
		53: `m"月"d"日"`,
		54: `[$-411]ggge"年"m"月"d"日"`,
		55: `yyyy"年"m"月"`,
		56: `m"月"d"日"`,
		57: "[$-411]ge.m.d",
		58: `[$-411]ggge"年"m"月"d"日"`,
	},
	localeKorean: {
		27: `yyyy"年" mm"月" dd"日"`,
		28: "mm-dd",
		29: "mm-dd",
		30: "mm-dd-yy",
		31: `yyyy"년" mm"월" dd"일"`,
		32: `h"시" mm"분"`,
		33: `h"시" mm"분" ss"초"`,
		34: "yyyy-mm-dd",
		35: "yyyy-mm-dd",
		36: `yyyy"年" mm"月" dd"日"`,
		50: `yyyy"年" mm"月" dd"日"`,
		51: "mm-dd",
		52: "yyyy-mm-dd",
		53: "yyyy-mm-dd",
		54: "mm-dd",
		55: "yyyy-mm-dd",
		56: "yyyy-mm-dd",
		57: `yyyy"年" mm"月" dd"日"`,
		58: "mm-dd",
	},
}

// builtinDateFallback is the built-in format used for the language-dependent
// built-in date formats when the workbook has no FORMAT record for them and
// was not written by an Asian version of Excel.
const builtinDateFallback = 14

// regionalFormats is how Excel shows the built-in dates and times 14 to 22.
// A workbook does not write their codes: Excel shows them as the regional
// settings of the system ask, as it does the date formats its Format Cells
// dialog marks with an asterisk. A short date is 1/15/2024 in the United
// States and 15/01/2024 in France.
type regionalFormats struct {
	date     string // the short date, format 14: m/d/yyyy
	dateTime string // format 22, if it is not date followed by hour24:mm
	day      string // the day of formats 15 and 16: d or dd
	daySep   string // between the day and the month in formats 15 and 16
	monthSep string // between the month and the year in formats 15 and 17
	hour12   string // the hour of formats 18 and 19, with AM/PM: h or hh
	hour24   string // the hour of formats 20 to 22: h or hh

	// lcid is the Windows language of the system, such as 0x40C for
	// French (France), or 0 if locales does not know it. It names the
	// months and days of the formats that do not ask for a language, and
	// gives the long date and time of [$-F800] and [$-F400].
	lcid uint16
}

// code returns the code of the built-in format ifmt, if it is one of 14 to
// 22.
func (r *regionalFormats) code(ifmt uint16) (string, bool) {
	switch ifmt {
	case 14:
		return r.date, true
	case 15:
		return r.day + r.daySep + "mmm" + r.monthSep + "yy", true
	case 16:
		return r.day + r.daySep + "mmm", true
	case 17:
		return "mmm" + r.monthSep + "yy", true
	case 18:
		return r.hour12 + ":mm AM/PM", true
	case 19:
		return r.hour12 + ":mm:ss AM/PM", true
	case 20:
		return r.hour24 + ":mm", true
	case 21:
		return r.hour24 + ":mm:ss", true
	case 22:
		if r.dateTime != "" {
			return r.dateTime, true
		}
		return r.date + " " + r.hour24 + ":mm", true
	}
	return "", false
}

const countryUS = 1

var regions = map[uint16]regionalFormats{
	1:   {date: "m/d/yyyy", day: "d", daySep: "-", monthSep: "-", hour12: "h", hour24: "h", lcid: 0x0409},                            // United States
	3:   {date: "dd/mm/yyyy", day: "dd", daySep: "-", monthSep: "-", hour12: "hh", hour24: "hh", lcid: 0x080A},                       // Latin America, except Brazil
	7:   {date: "dd.mm.yyyy", day: "dd", daySep: ".", monthSep: ".", hour12: "h", hour24: "h", lcid: 0x0419},                         // Russia
	20:  {date: "dd/mm/yyyy", day: "dd", daySep: "-", monthSep: "-", hour12: "hh", hour24: "hh", lcid: 0x0C01},                       // Egypt
	30:  {date: "d/m/yyyy", day: "d", daySep: "-", monthSep: "-", hour12: "h", hour24: "h", lcid: 0x0408},                            // Greece
	31:  {date: "d-m-yyyy", day: "d", daySep: "-", monthSep: "-", hour12: "h", hour24: "h", lcid: 0x0413},                            // Netherlands
	32:  {date: "d/mm/yyyy", day: "d", daySep: "-", monthSep: "-", hour12: "h", hour24: "h", lcid: 0x080C},                           // Belgium
	33:  {date: "dd/mm/yyyy", day: "dd", daySep: "-", monthSep: "-", hour12: "h", hour24: "hh", lcid: 0x040C},                        // France
	34:  {date: "dd/mm/yyyy", day: "dd", daySep: "-", monthSep: "-", hour12: "h", hour24: "h", lcid: 0x0C0A},                         // Spain
	36:  {date: "yyyy.mm.dd", day: "dd", daySep: ".", monthSep: ".", hour12: "h", hour24: "h", lcid: 0x040E},                         // Hungary
	39:  {date: "dd/mm/yyyy", day: "dd", daySep: "-", monthSep: "-", hour12: "h", hour24: "h", lcid: 0x0410},                         // Italy
	41:  {date: "dd.mm.yyyy", day: "dd", daySep: ". ", monthSep: " ", hour12: "h", hour24: "hh", lcid: 0x0807},                       // Switzerland
	43:  {date: "dd.mm.yyyy", day: "dd", daySep: ".", monthSep: ".", hour12: "h", hour24: "hh", lcid: 0x0C07},                        // Austria
	44:  {date: "dd/mm/yyyy", day: "dd", daySep: "-", monthSep: "-", hour12: "h", hour24: "hh", lcid: 0x0809},                        // United Kingdom
	45:  {date: "dd-mm-yyyy", day: "dd", daySep: "-", monthSep: "-", hour12: "h", hour24: "hh", lcid: 0x0406},                        // Denmark
	46:  {date: "yyyy-mm-dd", day: "dd", daySep: "-", monthSep: "-", hour12: "h", hour24: "hh", lcid: 0x041D},                        // Sweden
	47:  {date: "dd.mm.yyyy", day: "dd", daySep: ".", monthSep: ".", hour12: "h", hour24: "hh", lcid: 0x0414},                        // Norway
	48:  {date: "yyyy-mm-dd", day: "dd", daySep: "-", monthSep: "-", hour12: "h", hour24: "hh", lcid: 0x0415},                        // Poland
	49:  {date: "dd.mm.yyyy", day: "dd", daySep: ". ", monthSep: " ", hour12: "h", hour24: "hh", lcid: 0x0407},                       // Germany
	52:  {date: "dd/mm/yyyy", day: "dd", daySep: "-", monthSep: "-", hour12: "hh", hour24: "hh", lcid: 0x080A},                       // Mexico
	55:  {date: "d/m/yyyy", day: "d", daySep: "/", monthSep: "/", hour12: "h", hour24: "hh", lcid: 0x0416},                           // Brazil
	61:  {date: "d/mm/yyyy", day: "d", daySep: "-", monthSep: "-", hour12: "h", hour24: "h", lcid: 0x0C09},                           // Australia
	64:  {date: "d/mm/yyyy", day: "d", daySep: "-", monthSep: "-", hour12: "h", hour24: "h", lcid: 0x1409},                           // New Zealand
	66:  {date: "d/m/yyyy", day: "d", daySep: "-", monthSep: "-", hour12: "h", hour24: "h"},                                          // Thailand
	81:  {date: "yyyy/m/d", day: "d", daySep: "-", monthSep: "-", hour12: "h", hour24: "h", lcid: 0x0411},                            // Japan
	82:  {date: "yyyy-mm-dd", day: "dd", daySep: "-", monthSep: "-", hour12: "h", hour24: "h", lcid: 0x0412},                         // Korea
	84:  {date: "dd/mm/yyyy", day: "dd", daySep: "-", monthSep: "-", hour12: "h", hour24: "h", lcid: 0x042A},                         // Viet Nam
	86:  {date: "yyyy/m/d", dateTime: "yyyy-m-d h:mm", day: "d", daySep: "-", monthSep: "-", hour12: "h", hour24: "h", lcid: 0x0804}, // China
	90:  {date: "dd.mm.yyyy", day: "dd", daySep: ".", monthSep: ".", hour12: "h", hour24: "hh", lcid: 0x041F},                        // Turkey
	213: {date: "dd-mm-yyyy", day: "dd", daySep: "-", monthSep: "-", hour12: "h", hour24: "h", lcid: 0x1401},                         // Algeria
	216: {date: "dd-mm-yyyy", day: "dd", daySep: "-", monthSep: "-", hour12: "h", hour24: "h", lcid: 0x1801},                         // Morocco
	218: {date: "dd/mm/yyyy", day: "dd", daySep: "-", monthSep: "-", hour12: "hh", hour24: "hh", lcid: 0x1001},                       // Libya
	351: {date: "dd-mm-yyyy", day: "dd", daySep: "-", monthSep: "-", hour12: "h", hour24: "h", lcid: 0x0816},                         // Portugal
	354: {date: "d.m.yyyy", day: "d", daySep: ".", monthSep: ".", hour12: "h", hour24: "hh", lcid: 0x040F},                           // Iceland
	358: {date: "d.m.yyyy", day: "d", daySep: ".", monthSep: ".", hour12: "h", hour24: "h", lcid: 0x040B},                            // Finland
	420: {date: "d.m.yyyy", day: "d", daySep: ".", monthSep: ".", hour12: "h", hour24: "h", lcid: 0x0405},                            // Czech Republic
	886: {date: "yyyy/m/d", day: "d", daySep: "-", monthSep: "-", hour12: "hh", hour24: "hh", lcid: 0x0404},                          // Taiwan
	961: {date: "dd/mm/yyyy", day: "dd", daySep: "-", monthSep: "-", hour12: "hh", hour24: "hh", lcid: 0x3001},                       // Lebanon
	962: {date: "dd/mm/yyyy", day: "dd", daySep: "-", monthSep: "-", hour12: "hh", hour24: "hh", lcid: 0x2C01},                       // Jordan
	963: {date: "dd/mm/yyyy", day: "dd", daySep: "-", monthSep: "-", hour12: "hh", hour24: "hh", lcid: 0x2801},                       // Syria
	964: {date: "dd/mm/yyyy", day: "dd", daySep: "-", monthSep: "-", hour12: "hh", hour24: "hh", lcid: 0x0801},                       // Iraq
	965: {date: "dd/mm/yyyy", day: "dd", daySep: "-", monthSep: "-", hour12: "hh", hour24: "hh", lcid: 0x3401},                       // Kuwait
	966: {date: "dd/mm/yyyy", day: "dd", daySep: "-", monthSep: "-", hour12: "hh", hour24: "hh"},                                     // Saudi Arabia
	971: {date: "dd/mm/yyyy", day: "dd", daySep: "-", monthSep: "-", hour12: "hh", hour24: "hh", lcid: 0x3801},                       // United Arab Emirates
	972: {date: "dd/mm/yyyy", day: "dd", daySep: "-", monthSep: "-", hour12: "h", hour24: "hh", lcid: 0x040D},                        // Israel
	974: {date: "dd/mm/yyyy", day: "dd", daySep: "-", monthSep: "-", hour12: "hh", hour24: "hh", lcid: 0x4001},                       // Qatar
	981: {date: "yyyy/mm/dd", day: "dd", daySep: "-", monthSep: "-", hour12: "hh", hour24: "hh"},                                     // Iran
}

func regionOfCountry(countries ...uint16) regionalFormats {
	for _, c := range countries {
		if r, ok := regions[c]; ok {
			return r
		}
	}
	return regions[countryUS]
}

// locale is a language whose dates Excel writes in a way of its own: the
// Chinese, Japanese and Korean ones have their own built-in formats, AM/PM
// markers, weekday names (aaa) and calendars (g and e).
type locale uint8

const (
	localeDefault locale = iota
	localeChineseSimplified
	localeChineseTraditional
	localeJapanese
	localeKorean
)

// localeOfLCID returns the locale of a Windows language ID, such as 0x411
// in [$-411]. The high bits, which choose a calendar, are ignored.
func localeOfLCID(lcid uint64) locale {
	switch lcid & 0xFFFF {
	case 0x0804, 0x1004: // China, Singapore
		return localeChineseSimplified
	case 0x0404, 0x0C04, 0x1404: // Taiwan, Hong Kong, Macao
		return localeChineseTraditional
	case 0x0411:
		return localeJapanese
	case 0x0412:
		return localeKorean
	}
	return localeDefault
}

// localeOfCountry returns the locale of an Excel country code, which is
// the international dialing code of the country, as a COUNTRY record holds
// it.
func localeOfCountry(country uint16) locale {
	switch country {
	case 86:
		return localeChineseSimplified
	case 886:
		return localeChineseTraditional
	case 81:
		return localeJapanese
	case 82:
		return localeKorean
	}
	return localeDefault
}

// era is a period of a calendar that counts years from its start.
type era struct {
	start          time.Time
	name, initials string
}

// japaneseEras are the eras of the Japanese calendar since 1868, as
// [$-411]ggge shows them: 令和6 for 2024.
var japaneseEras = [...]era{
	{time.Date(1868, time.October, 23, 0, 0, 0, 0, time.UTC), "明治", "M"},
	{time.Date(1912, time.July, 30, 0, 0, 0, 0, time.UTC), "大正", "T"},
	{time.Date(1926, time.December, 25, 0, 0, 0, 0, time.UTC), "昭和", "S"},
	{time.Date(1989, time.January, 8, 0, 0, 0, 0, time.UTC), "平成", "H"},
	{time.Date(2019, time.May, 1, 0, 0, 0, 0, time.UTC), "令和", "R"},
}

// asianDayNames holds the one-character weekday names of aaa, from Sunday;
// aaaa adds asianDaySuffix to them.
var (
	asianDayNames = map[locale][7]string{
		localeChineseSimplified:  {"日", "一", "二", "三", "四", "五", "六"},
		localeChineseTraditional: {"日", "一", "二", "三", "四", "五", "六"},
		localeJapanese:           {"日", "月", "火", "水", "木", "金", "土"},
		localeKorean:             {"일", "월", "화", "수", "목", "금", "토"},
	}
	asianDayPrefix = map[locale]string{
		localeChineseSimplified:  "星期",
		localeChineseTraditional: "星期",
	}
	asianDaySuffix = map[locale]string{
		localeJapanese: "曜日",
		localeKorean:   "요일",
	}
	asianAMPM = map[locale][2]string{
		localeChineseSimplified:  {"上午", "下午"},
		localeChineseTraditional: {"上午", "下午"},
		localeJapanese:           {"午前", "午後"},
		localeKorean:             {"오전", "오후"},
	}
)

// chineseAMPM is how Chinese format codes write their AM/PM marker.
const chineseAMPM = "上午/下午"

// buddhistEraOffset is how many years the Buddhist calendar, which the codes
// bb and bbbb show, runs ahead of the Gregorian one: 2567 for 2024.
const buddhistEraOffset = 543

var (
	monthNames = [...]string{
		"January", "February", "March", "April", "May", "June", "July",
		"August", "September", "October", "November", "December",
	}
	dayNames = [...]string{
		"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday",
	}

	// march1900 is the first day the 1900 date system counts correctly:
	// before it, Excel counts a February 29, 1900 that did not exist.
	march1900 = time.Date(1900, time.March, 1, 0, 0, 0, 0, time.UTC)
)

// numFormat is a compiled number format code. A nil *numFormat is the
// General format.
type numFormat struct {
	// isDate reports whether numbers with this format are dates. It decides
	// between TypeDate and TypeNumeric.
	isDate bool

	// sections holds the format's sections: for positive numbers, negative
	// numbers, zero and text, in that order. A format may have fewer.
	sections []fmtSection

	// numSections counts the sections that render numbers: the first ones,
	// up to three, without the text section.
	numSections int

	// textSection is the index of the section that renders text, or -1:
	// the fourth section, or the last one if it holds an '@'.
	textSection int
}

// fmtSection is one ';'-separated section of a number format code.
type fmtSection struct {
	tokens []fmtToken

	// date reports whether the section renders a date or a time rather
	// than a number.
	date bool

	// text reports whether the section holds an '@', where text goes.
	text bool

	// cond is the section's condition, such as [>100], or nil.
	cond *condition

	// invalid reports whether the section's digit placeholders do not
	// form a number, such as a fraction without a denominator. Numbers
	// using it are shown as General.
	invalid bool

	layout fmtLayout

	// digits holds the section's digit placeholders ('0', '#' or '?'), by
	// the part of the number they show.
	digits [roleCount][]byte

	// thousands reports whether the integer part is grouped by thousands.
	thousands bool

	// percent counts the '%' signs: each one multiplies the number by 100.
	percent int

	// scale counts the commas after the last digit placeholder: each one
	// divides the number by 1000.
	scale int

	// expPlus reports whether the exponent shows its sign when positive:
	// E+ rather than E-.
	expPlus bool

	// fixedDen is the denominator written in a fraction, such as 8 in
	// # ?/8, or 0.
	fixedDen int64

	// hour12 reports whether hours use a 12-hour clock (AM/PM).
	hour12 bool

	// elapsed reports whether the section shows an elapsed time, such as
	// [h]:mm: it then shows negative numbers after a minus sign.
	elapsed bool

	// locale is the language the section asks for, such as Japanese for
	// [$-411], or localeDefault.
	locale locale

	// lcid is the Windows language the section asks for, such as 0x40C for
	// French (France) in [$-40C], or 0 for the language of the system.
	lcid uint16

	// system is the format of the system the section stands for, such as
	// the long date of [$-F800], or systemNone.
	system systemFormat

	// genitive reports whether the section's months are declined, as
	// Windows declines them in its long dates after a day: 15 января.
	genitive bool

	// fracSeconds is the number of fractional-second digits shown.
	fracSeconds int
}

// systemFormat is a format the system settings give, which a section
// stands for.
type systemFormat uint8

const (
	systemNone     systemFormat = iota
	systemLongDate              // [$-F800] or [$-x-sysdate]
	systemLongTime              // [$-F400] or [$-x-systime]
)

// fmtLayout is how a section lays out a number.
type fmtLayout uint8

const (
	layoutDecimal    fmtLayout = iota // 1,234.56
	layoutScientific                  // 1.23E+03
	layoutFraction                    // 1 1/4
)

// digitRole is the part of a number a digit placeholder shows.
type digitRole uint8

const (
	roleInt  digitRole = iota // the integer part, or the mantissa's
	roleFrac                  // the decimals, or the mantissa's
	roleExp                   // the exponent
	roleNum                   // the numerator of a fraction
	roleDen                   // the denominator of a fraction
	roleCount
)

type tokenKind uint8

const (
	tokLiteral     tokenKind = iota
	tokDigit                 // a digit placeholder: ch is '0', '#' or '?'
	tokPoint                 // the decimal point
	tokGeneral               // the number as General
	tokText                  // '@': the text of a text cell
	tokExponent              // E+ or E-: text holds the E as written
	tokSlash                 // the '/' of a fraction
	tokDenominator           // a fixed denominator, written in text
	tokYear
	tokMonth
	tokDay
	tokHour
	tokMinute
	tokSecond
	tokFracSecond   // '.' and fractional-second digits
	tokAMPM         // text holds the spelling: AM/PM, am/pm, A/P, a/p or 上午/下午
	tokEra          // g, gg or ggg: the era of an Asian calendar
	tokEraYear      // e or ee: the year in the era
	tokBuddhistYear // bb or bbbb: the year of the Buddhist calendar
	tokDayOfWeek    // aaa or aaaa: the day of the week in an Asian language
	tokElapsedHours
	tokElapsedMinutes
	tokElapsedSeconds
)

type fmtToken struct {
	kind tokenKind
	text string    // literal text, or the AM/PM spelling
	ch   byte      // the digit placeholder
	n    int       // run length, e.g. 4 for "yyyy"
	role digitRole // the part of the number a digit placeholder shows
}

// condition is the condition of a section, such as [>=1000], which
// selects the section for the numbers that meet it.
type condition struct {
	op    string
	value float64
}

// parseCondition parses the inside of a condition's brackets, such as
// ">=1000".
func parseCondition(inner string) (*condition, bool) {
	for _, op := range [...]string{"<=", ">=", "<>", "<", ">", "="} {
		if !strings.HasPrefix(inner, op) {
			continue
		}
		value, err := strconv.ParseFloat(strings.TrimSpace(inner[len(op):]), 64)
		if err != nil {
			return nil, false
		}
		return &condition{op: op, value: value}, true
	}
	return nil, false
}

func (c *condition) matches(v float64) bool {
	switch c.op {
	case "<":
		return v < c.value
	case "<=":
		return v <= c.value
	case ">":
		return v > c.value
	case ">=":
		return v >= c.value
	case "<>":
		return v != c.value
	default:
		return v == c.value
	}
}

// negative reports whether the condition only holds for numbers that are
// not positive, such as [<0]: Excel then shows them without a minus sign,
// as it does in the negative section of a format without conditions.
func (c *condition) negative() bool {
	return (c.op == "<" || c.op == "<=") && c.value <= 0
}

// positive reports whether the condition holds for all the numbers that are
// not negative, such as [>=0], so that the other numbers are the negative
// ones.
func (c *condition) positive() bool {
	return (c.op == ">" || c.op == ">=") && c.value == 0
}

// newNumFormat compiles the number format ifmt of a workbook whose FORMAT
// records are formats, written by a version of Excel in language loc, on a
// system with the regional formats region. It returns nil for General.
func newNumFormat(formats map[uint16]string, ifmt uint16, loc locale, region *regionalFormats) *numFormat {
	code, ok := formats[ifmt]
	if !ok {
		code, ok = asianBuiltinFormats[loc][ifmt]
	}
	if !ok {
		code, ok = region.code(ifmt)
	}
	if !ok {
		code, ok = builtinFormats[ifmt]
	}
	if !ok && isBuiltinDateFormat(ifmt) {
		code, ok = region.code(builtinDateFallback)
	}
	if !ok {
		return nil
	}

	nf := compileFormat(code)
	nf.isDate = isDateXFECode(formats, ifmt)
	nf.resolveSystemFormats(region)
	return nf
}

// resolveSystemFormats replaces the sections that stand for a format of the
// system, such as the long date of [$-F800], with that format, in their
// language or else in the language of region. Excel ignores the code that
// follows them, which is the format of the system that wrote them. A
// section whose language is unknown keeps that code.
func (nf *numFormat) resolveSystemFormats(region *regionalFormats) {
	for i := range nf.sections {
		sec := &nf.sections[i]
		if sec.system == systemNone {
			continue
		}

		lcid := sec.lcid
		if lcid == 0 {
			lcid = region.lcid
		}
		data := localeDataOf(lcid)
		if data == nil {
			continue
		}

		code := data.longDate
		if sec.system == systemLongTime {
			code = data.longTime
		}
		if code == "" {
			// A calendar whose months are not the Gregorian ones, such
			// as the Hijri calendar of Saudi Arabia: the section keeps
			// the code Excel wrote after [$-F800].
			continue
		}
		resolved := compileSection(code)
		resolved.system, resolved.lcid, resolved.cond = sec.system, lcid, sec.cond
		resolved.locale = localeOfLCID(uint64(lcid))
		for _, tok := range resolved.tokens {
			if tok.kind == tokDay && tok.n <= 2 {
				resolved.genitive = true
			}
		}
		*sec = resolved
	}
}

// compileFormat compiles a number format code.
func compileFormat(code string) *numFormat {
	nf := &numFormat{textSection: -1}
	if code == "" || strings.EqualFold(code, "General") {
		return nf
	}

	for _, s := range splitSections(code) {
		nf.sections = append(nf.sections, compileSection(s))
	}

	n := len(nf.sections)
	switch {
	case n >= 4:
		nf.numSections, nf.textSection = 3, 3
	case nf.sections[n-1].text:
		nf.numSections, nf.textSection = n-1, n-1
	default:
		nf.numSections = n
	}
	return nf
}

// splitSections splits a format code on the ';' that separate its sections.
func splitSections(code string) []string {
	var sections []string
	start := 0
	for i := 0; i < len(code); i++ {
		switch code[i] {
		case '\\', '!', '_', '*':
			i++ // the next character is this one's argument
		case '"':
			if j := strings.IndexByte(code[i+1:], '"'); j >= 0 {
				i += j + 1
			} else {
				i = len(code)
			}
		case '[':
			if j := strings.IndexByte(code[i:], ']'); j >= 0 {
				i += j
			}
		case ';':
			sections = append(sections, code[start:i])
			start = i + 1
		}
	}
	return append(sections, code[start:])
}

func isDigitPlaceholder(c byte) bool {
	return c == '0' || c == '#' || c == '?'
}

// runLength returns how many times s[i], compared case-insensitively,
// repeats from i.
func runLength(s string, i int) int {
	c := lower(s[i])
	n := 1
	for i+n < len(s) && lower(s[i+n]) == c {
		n++
	}
	return n
}

func lower(c byte) byte {
	if 'A' <= c && c <= 'Z' {
		return c + 'a' - 'A'
	}
	return c
}

func hasPrefixFold(s, prefix string) bool {
	return len(s) >= len(prefix) && strings.EqualFold(s[:len(prefix)], prefix)
}

// compileSection compiles one section of a format code.
func compileSection(s string) fmtSection {
	sec := fmtSection{date: isDateFormatCode(s) || hasElapsedTime(s)}
	afterPoint := false

	// role returns the part of the number the next digit placeholder shows;
	// numerators are found once the whole section is read.
	role := func() digitRole {
		switch {
		case sec.layout == layoutScientific:
			return roleExp
		case sec.layout == layoutFraction:
			return roleDen
		case afterPoint:
			return roleFrac
		default:
			return roleInt
		}
	}

	literal := func(text string) {
		if n := len(sec.tokens); n > 0 && sec.tokens[n-1].kind == tokLiteral {
			sec.tokens[n-1].text += text
			return
		}
		sec.tokens = append(sec.tokens, fmtToken{kind: tokLiteral, text: text})
	}
	add := func(kind tokenKind, n int) {
		sec.tokens = append(sec.tokens, fmtToken{kind: kind, n: n})
	}
	// nextRune returns the length in bytes of the character at i.
	nextRune := func(i int) int {
		_, size := utf8.DecodeRuneInString(s[i:])
		return size
	}

	for i := 0; i < len(s); {
		c := s[i]
		switch {
		case c == '"':
			end := strings.IndexByte(s[i+1:], '"')
			if end < 0 {
				end = len(s) - i - 1
			}
			literal(s[i+1 : i+1+end])
			i += end + 2

		case c == '\\' || c == '!' || c == '_' || c == '*':
			i++
			if i >= len(s) {
				if c == '!' {
					literal("!")
				}
				break
			}
			size := nextRune(i)
			switch c {
			case '\\', '!':
				// Excel shows the next character as it is.
				literal(s[i : i+size])
			case '_':
				// Padding as wide as the next character.
				literal(" ")
			}
			// '*' repeats the next character to fill the cell: drop it.
			i += size

		case c == '[':
			end := strings.IndexByte(s[i:], ']')
			if end < 0 {
				literal("[")
				i++
				break
			}
			sec.compileBracket(s[i+1:i+end], literal, add)
			i += end + 1

		case hasPrefixFold(s[i:], "General"):
			add(tokGeneral, 0)
			i += len("General")

		case c == '@':
			add(tokText, 0)
			sec.text = true
			i++

		case sec.date:
			i += sec.compileDateChar(s, i, literal, add)

		case isDigitPlaceholder(c):
			sec.tokens = append(sec.tokens, fmtToken{kind: tokDigit, ch: c, role: role()})
			i++

		case c == '.' && !afterPoint && sec.layout == layoutDecimal:
			add(tokPoint, 0)
			afterPoint = true
			i++

		case c == ',':
			n := runLength(s, i)
			afterDigit := len(sec.tokens) > 0 && sec.tokens[len(sec.tokens)-1].kind == tokDigit
			beforeDigit := i+n < len(s) && isDigitPlaceholder(s[i+n])
			switch {
			case afterDigit && beforeDigit && !afterPoint:
				sec.thousands = true
			case afterDigit && !beforeDigit:
				sec.scale += n
			default:
				literal(s[i : i+n])
			}
			i += n

		case c == '%':
			sec.percent++
			literal("%")
			i++

		case (c == 'E' || c == 'e') && i+1 < len(s) && (s[i+1] == '+' || s[i+1] == '-') && sec.layout == layoutDecimal:
			sec.tokens = append(sec.tokens, fmtToken{kind: tokExponent, text: s[i : i+1]})
			sec.layout = layoutScientific
			sec.expPlus = s[i+1] == '+'
			i += 2

		case c == '/' && sec.layout == layoutDecimal && !afterPoint && sec.digitBeforeSlash():
			add(tokSlash, 0)
			sec.layout = layoutFraction
			i++

			// A denominator written in digits, such as 8 in # ?/8.
			j := i
			for j < len(s) && '0' <= s[j] && s[j] <= '9' {
				j++
			}
			if j > i && s[i] != '0' {
				den, err := strconv.ParseInt(s[i:j], 10, 64)
				if err != nil || den > maxDenominator {
					sec.invalid = true
				}
				sec.fixedDen = den
				sec.tokens = append(sec.tokens, fmtToken{kind: tokDenominator, text: s[i:j]})
				i = j
			}

		default:
			size := nextRune(i)
			literal(s[i : i+size])
			i += size
		}
	}

	if sec.date {
		sec.resolveMinutes()
		sec.resolveElapsed()
	} else {
		sec.collectDigits()
	}
	return sec
}

// maxDenominator is the largest denominator a fraction shows, so that the
// arithmetic on fractions stays within an int64.
const maxDenominator = 999_999_999

// digitBeforeSlash reports whether the last code before a '/', spaces
// aside, is a digit placeholder: the '/' is then a fraction's.
func (sec *fmtSection) digitBeforeSlash() bool {
	for i := len(sec.tokens) - 1; i >= 0; i-- {
		tok := sec.tokens[i]
		if tok.kind != tokLiteral || strings.TrimSpace(tok.text) != "" {
			return tok.kind == tokDigit
		}
	}
	return false
}

// collectDigits finds the numerator of a fraction, which is the run of
// digit placeholders before the '/', and gathers the digit placeholders of
// the section by role.
func (sec *fmtSection) collectDigits() {
	if sec.layout == layoutFraction {
		slash := 0
		for sec.tokens[slash].kind != tokSlash {
			slash++
		}

		i := slash - 1
		for sec.tokens[i].kind == tokLiteral {
			i-- // spaces before the '/'
		}
		for ; i >= 0 && sec.tokens[i].kind == tokDigit; i-- {
			sec.tokens[i].role = roleNum
		}
	}

	for _, tok := range sec.tokens {
		if tok.kind == tokDigit {
			sec.digits[tok.role] = append(sec.digits[tok.role], tok.ch)
		}
	}

	switch sec.layout {
	case layoutScientific:
		sec.invalid = sec.invalid || len(sec.digits[roleExp]) == 0
	case layoutFraction:
		sec.invalid = sec.invalid || (len(sec.digits[roleDen]) == 0 && sec.fixedDen == 0)
	}
}

// hasElapsedTime reports whether a section has an elapsed-time code such as
// [h], which isDateFormatCode does not see because it skips brackets.
func hasElapsedTime(s string) bool {
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '\\', '!', '_', '*':
			i++
		case '"':
			j := strings.IndexByte(s[i+1:], '"')
			if j < 0 {
				return false
			}
			i += j + 1
		case '[':
			j := strings.IndexByte(s[i:], ']')
			if j < 0 {
				return false
			}
			inner := s[i+1 : i+j]
			if inner != "" && runLength(inner, 0) == len(inner) && strings.ContainsRune("hms", rune(lower(inner[0]))) {
				return true
			}
			i += j
		}
	}
	return false
}

// compileBracket compiles a bracketed part of a section, such as a color,
// a currency, an elapsed time or a condition.
func (sec *fmtSection) compileBracket(inner string, literal func(string), add func(tokenKind, int)) {
	switch {
	case strings.HasPrefix(inner, "$"):
		// [$€-40C]: a currency symbol, then a language ID, which names
		// the months and days.
		symbol := inner[1:]
		if j := strings.IndexByte(symbol, '-'); j >= 0 {
			sec.setLanguage(symbol[j+1:])
			symbol = symbol[:j]
		}
		if symbol != "" {
			literal(symbol)
		}
	case strings.HasPrefix(inner, "<") || strings.HasPrefix(inner, ">") || strings.HasPrefix(inner, "="):
		if cond, ok := parseCondition(inner); ok && sec.cond == nil {
			sec.cond = cond
		}
	case sec.date && inner != "" && runLength(inner, 0) == len(inner):
		switch lower(inner[0]) {
		case 'h':
			add(tokElapsedHours, len(inner))
		case 'm':
			add(tokElapsedMinutes, len(inner))
		case 's':
			add(tokElapsedSeconds, len(inner))
		}
	}
	// Anything else is a color, such as [Red], or another setting that
	// does not change the text.
}

// setLanguage sets the language of the section from the language tag of a
// [$-...] bracket: a Windows language ID in hexadecimal, such as 40C, whose
// high bits choose a calendar or digits, or x-sysdate or x-systime. The IDs
// F800 and F400 stand for the long date and time of the system, and F800
// with a language, such as FC19, for the long date of that language.
func (sec *fmtSection) setLanguage(tag string) {
	switch strings.ToLower(tag) {
	case "x-sysdate":
		sec.system = systemLongDate
		return
	case "x-systime":
		sec.system = systemLongTime
		return
	}

	id, err := strconv.ParseUint(tag, 16, 32)
	if err != nil {
		return
	}

	lcid := uint16(id)
	switch {
	case lcid&0xF800 == 0xF800:
		sec.system, lcid = systemLongDate, lcid&^0xF800
	case lcid&0xFC00 == 0xF400:
		sec.system, lcid = systemLongTime, lcid&^0xF400
	}
	sec.lcid = lcid
	if loc := localeOfLCID(uint64(lcid)); loc != localeDefault {
		sec.locale = loc
	}
}

// compileDateChar compiles the date or time code at s[i] and returns its
// length in bytes.
func (sec *fmtSection) compileDateChar(s string, i int, literal func(string), add func(tokenKind, int)) int {
	add2 := func(kind tokenKind) int {
		n := runLength(s, i)
		add(kind, n)
		return n
	}

	if strings.HasPrefix(s[i:], chineseAMPM) {
		sec.tokens = append(sec.tokens, fmtToken{kind: tokAMPM, text: chineseAMPM})
		sec.hour12 = true
		return len(chineseAMPM)
	}

	switch lower(s[i]) {
	case 'y':
		return add2(tokYear)
	case 'e':
		return add2(tokEraYear)
	case 'g':
		return add2(tokEra)
	case 'b':
		return add2(tokBuddhistYear)
	case 'm':
		return add2(tokMonth)
	case 'd':
		return add2(tokDay)
	case 'h':
		return add2(tokHour)
	case 's':
		return add2(tokSecond)
	case 'a':
		for _, spelling := range [...]string{"AM/PM", "A/P"} {
			if hasPrefixFold(s[i:], spelling) {
				sec.tokens = append(sec.tokens, fmtToken{kind: tokAMPM, text: s[i : i+len(spelling)]})
				sec.hour12 = true
				return len(spelling)
			}
		}
		if n := runLength(s, i); n >= 3 {
			add(tokDayOfWeek, n)
			return n
		}
	case '.':
		if n := len(sec.tokens); n > 0 && (sec.tokens[n-1].kind == tokSecond || sec.tokens[n-1].kind == tokElapsedSeconds) &&
			i+1 < len(s) && s[i+1] == '0' {
			digits := runLength(s, i+1)
			sec.fracSeconds = min(digits, 3)
			add(tokFracSecond, sec.fracSeconds)
			return 1 + digits
		}
	}

	size := 1
	if s[i] >= utf8.RuneSelf {
		_, size = utf8.DecodeRuneInString(s[i:])
	}
	literal(s[i : i+size])
	return size
}

// resolveMinutes turns the "m" and "mm" codes that follow an hour, come
// before a second or follow a second and a ':' into minutes; the others are
// months.
func (sec *fmtSection) resolveMinutes() {
	prev, sep := tokLiteral, ""
	for i := range sec.tokens {
		tok := &sec.tokens[i]
		switch tok.kind {
		case tokLiteral:
			sep += tok.text
			continue
		case tokMonth:
			afterSecond := (prev == tokSecond || prev == tokElapsedSeconds) && sep == ":"
			if tok.n <= 2 && (prev == tokHour || prev == tokElapsedHours || afterSecond || sec.secondFollows(i)) {
				tok.kind = tokMinute
			}
		}
		prev, sep = tok.kind, ""
	}
}

// resolveElapsed marks a section with an elapsed time, such as [h]:mm, and
// turns its other codes for the same unit into elapsed ones: Excel shows
// [h] and h as the same number of hours.
func (sec *fmtSection) resolveElapsed() {
	var hours, minutes, seconds bool
	for _, tok := range sec.tokens {
		switch tok.kind {
		case tokElapsedHours:
			hours = true
		case tokElapsedMinutes:
			minutes = true
		case tokElapsedSeconds:
			seconds = true
		}
	}
	sec.elapsed = hours || minutes || seconds

	for i := range sec.tokens {
		tok := &sec.tokens[i]
		switch {
		case tok.kind == tokHour && hours:
			tok.kind = tokElapsedHours
		case tok.kind == tokMinute && minutes:
			tok.kind = tokElapsedMinutes
		case tok.kind == tokSecond && seconds:
			tok.kind = tokElapsedSeconds
		}
	}
}

// secondFollows reports whether the next date or time code after token i
// is a second.
func (sec *fmtSection) secondFollows(i int) bool {
	for _, tok := range sec.tokens[i+1:] {
		if tok.kind != tokLiteral {
			return tok.kind == tokSecond || tok.kind == tokElapsedSeconds
		}
	}
	return false
}

// FormattedValue returns the text Excel displays for c, by applying the
// number format of its cell: "00123" for 123 formatted as 00000, "12.5%"
// for 0.125 formatted as 0.0%, "1.23E+04" for 12345 formatted as 0.00E+00,
// "3 1/4" for 3.25 formatted as # ?/?, "01/02/2024" for a date formatted
// as dd/mm/yyyy. c must come from this File.
//
// Numbers are rendered for an English (United States) locale: "." is the
// decimal point and "," the thousands separator. Dates follow the language
// the format asks for, such as [$-40C] for French, or else the country of
// the system that saved the workbook, which its COUNTRY record gives: the
// names of months and days ("15 janvier 2024"), the built-in short dates
// and times 14 to 22 ("15/01/2024" in France), and the system's long date
// and time that [$-F800] and [$-F400] stand for. The Chinese, Japanese and
// Korean date codes are rendered in their language: 上午/下午 and aaaa, and
// the eras of the Japanese and Taiwanese calendars (ggge), as are the
// built-in formats that Asian versions of Excel number 27 to 36 and 50 to
// 58.
//
// Text is rendered with the text section of the format, if it has one, such
// as @" kg"; error values are returned unchanged, booleans as TRUE or
// FALSE, and blank cells as an empty string.
func (f *File) FormattedValue(c Cell) string {
	switch c.Type {
	case TypeNumeric:
		v, _ := c.Value.(float64)
		return f.formatNumber(f.xfFormat(c.xf), v)
	case TypeDate:
		t, _ := c.Value.(time.Time)
		return f.formatDate(f.xfFormat(c.xf), t)
	case TypeString:
		s, _ := c.Value.(string)
		return f.xfFormat(c.xf).formatText(s)
	case TypeError:
		s, _ := c.Value.(string)
		return s
	case TypeBoolean:
		if b, _ := c.Value.(bool); b {
			return "TRUE"
		}
		return "FALSE"
	default:
		return ""
	}
}

// formatText renders s with the text section of nf.
func (nf *numFormat) formatText(s string) string {
	if nf == nil || nf.textSection < 0 {
		return s
	}

	var b strings.Builder
	for _, tok := range nf.sections[nf.textSection].tokens {
		switch tok.kind {
		case tokLiteral:
			b.WriteString(tok.text)
		case tokText, tokGeneral:
			b.WriteString(s)
		}
		// Number and date codes mean nothing for text.
	}
	return b.String()
}

// formatNumber renders v with nf.
func (f *File) formatNumber(nf *numFormat, v float64) string {
	if nf == nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return formatGeneral(v)
	}

	sec, signed := nf.section(v)
	switch {
	case sec == nil || sec.invalid:
		return formatGeneral(v)
	case sec.date:
		// A time section of a format that is not a date format, such as
		// [h]:mm, or the negative section of 0;yyyy. Excel cannot show
		// negative dates, but shows negative elapsed times.
		if v < 0 && !sec.elapsed {
			return formatGeneral(v)
		}
		return f.formatDateSection(sec, f.excelDateTime(v))
	}

	text, ok := sec.formatNumber(math.Abs(v))
	if !ok {
		return formatGeneral(v)
	}
	if signed && v < 0 {
		return "-" + text
	}
	return text
}

// section returns the section that renders v, or nil for General, and
// whether v's sign must be added to its text: negative numbers are shown
// without a minus sign in a section meant only for them.
func (nf *numFormat) section(v float64) (*fmtSection, bool) {
	n := nf.numSections
	if n == 0 {
		return nil, true
	}

	s := nf.sections
	c1 := s[0].cond
	var c2 *condition
	if n >= 2 {
		c2 = s[1].cond
	}

	if c1 == nil && c2 == nil {
		switch {
		case v < 0 && n >= 2:
			return &s[1], false
		case v == 0 && n >= 3:
			return &s[2], false
		default:
			return &s[0], true
		}
	}

	// A format of one section with a condition shows the numbers that meet
	// it, with their sign, and the others as General.
	if n == 1 {
		if c1.matches(v) {
			return &s[0], true
		}
		return nil, true
	}

	// With conditions, a number takes the first section whose condition it
	// meets. Otherwise it takes the third section if both of the first two
	// have a condition, or else the one without.
	switch {
	case c1 != nil && c1.matches(v):
		return &s[0], !c1.negative()
	case c2 != nil && c2.matches(v):
		return &s[1], !c2.negative()
	case c1 != nil && c2 != nil:
		if n >= 3 {
			return &s[2], true
		}
		return &s[0], true
	case c1 != nil && n >= 2:
		return &s[1], !c1.positive()
	default:
		return &s[0], true
	}
}

// numberDigits holds the digits a section shows for a number, by role. The
// integer digits have no leading zeros, and there are exactly as many
// decimals as the section has placeholders for them.
type numberDigits struct {
	digits [roleCount]string

	// expNegative reports whether the exponent is negative.
	expNegative bool

	// hideFraction reports whether a fraction is zero, and is shown as
	// spaces after the integer part.
	hideFraction bool
}

// formatNumber renders x, which is not negative, with the section. It
// reports false if the number grows too large to show, as 1E+300 does with
// the format 0%%% or ?/?.
func (sec *fmtSection) formatNumber(x float64) (string, bool) {
	if sec.layout != layoutScientific {
		// Excel shows the '%' of a scientific format, but neither it nor
		// trailing commas scale the number.
		for range sec.percent {
			x *= 100
		}
		for range sec.scale {
			x /= 1000
		}
	}
	if math.IsInf(x, 0) {
		return "", false
	}

	var d numberDigits
	switch sec.layout {
	case layoutScientific:
		d = sec.scientificDigits(x)
	case layoutFraction:
		var ok bool
		if d, ok = sec.fractionDigits(x); !ok {
			return "", false
		}
	default:
		d.digits[roleInt], d.digits[roleFrac] = decimalDigits(x, 0, len(sec.digits[roleFrac]))
	}
	return sec.render(x, d), true
}

// scientificDigits returns the digits of x, which is not negative, in
// scientific notation. With several placeholders for the integer part of
// the mantissa, the exponent is a multiple of their count: ##0.0E+0 shows
// 12345 as 12.3E+3, and 00.0E+0 as 01.2E+4.
func (sec *fmtSection) scientificDigits(x float64) numberDigits {
	intDigits := len(sec.digits[roleInt])
	step := 1
	if intDigits > 1 {
		step = intDigits
	}

	exp := 0
	if x != 0 {
		e := decimalExponent(x)
		if step > 1 {
			exp = e - ((e%step)+step)%step
		} else {
			exp = e - intDigits + 1
		}
	}

	var d numberDigits
	frac := len(sec.digits[roleFrac])
	d.digits[roleInt], d.digits[roleFrac] = decimalDigits(x, -exp, frac)
	if len(d.digits[roleInt]) > intDigits {
		// Rounding the mantissa added a digit, as in 9.99 shown as 0.0E+0.
		exp += step
		d.digits[roleInt], d.digits[roleFrac] = decimalDigits(x, -exp, frac)
	}

	d.expNegative = exp < 0
	if exp < 0 {
		exp = -exp
	}
	d.digits[roleExp] = strconv.Itoa(exp)
	return d
}

// fractionDigits returns the digits of x, which is not negative, as a
// fraction: a mixed number if the section has placeholders for an integer
// part, such as # ?/?, or else an improper fraction, such as ?/?. It reports
// false if the numerator of an improper fraction is too large.
func (sec *fmtSection) fractionDigits(x float64) (numberDigits, bool) {
	whole := math.Floor(x)
	var num, den int64
	if sec.fixedDen > 0 {
		den = sec.fixedDen
		num = int64(math.Round((x - whole) * float64(den)))
	} else {
		maxDen := int64(1)
		for range min(len(sec.digits[roleDen]), 9) {
			maxDen *= 10
		}
		num, den = excelFraction(x-whole, maxDen-1)
	}
	if num == den {
		whole, num = whole+1, 0
	}

	var d numberDigits
	d.digits[roleDen] = strconv.FormatInt(den, 10)
	if len(sec.digits[roleInt]) == 0 {
		improper := whole*float64(den) + float64(num)
		if math.IsInf(improper, 0) {
			return d, false
		}
		d.digits[roleNum], _ = decimalDigits(improper, 0, 0)
		if d.digits[roleNum] == "" {
			d.digits[roleNum] = "0"
		}
		return d, true
	}

	d.digits[roleInt], _ = decimalDigits(whole, 0, 0)
	d.digits[roleNum] = strconv.FormatInt(num, 10)
	if num == 0 {
		// Excel shows the integer part alone, and 0 rather than nothing.
		d.hideFraction = true
		if whole == 0 {
			d.digits[roleInt] = "0"
		}
	}
	return d, true
}

// excelFraction returns the fraction Excel shows for x, which is in [0, 1),
// with denominators of at most maxDen: the last convergent of the continued
// fraction of x whose denominator fits. It is not always the closest
// fraction: Excel shows 0.7 as 2/3 rather than 5/7 with one digit, and π - 3
// as 1/7 rather than 14/99 with two.
func excelFraction(x float64, maxDen int64) (num, den int64) {
	p0, q0, p1, q1 := int64(0), int64(1), int64(1), int64(0)
	for b := x; ; {
		a := math.Floor(b)
		if a > float64(maxDen) {
			break
		}
		q2 := q0 + int64(a)*q1
		if q2 > maxDen {
			break
		}
		p0, q0, p1, q1 = p1, q1, p0+int64(a)*p1, q2
		if b == a {
			break
		}
		b = 1 / (b - a)
	}
	return p1, q1
}

// render writes the tokens of the section with the digits of d. x is the
// number, for the General code.
func (sec *fmtSection) render(x float64, d numberDigits) string {
	var b strings.Builder

	// writeRight writes the i-th of the placeholders ph, which show the
	// digits right-aligned; the first one also shows the digits that have
	// no placeholder.
	writeRight := func(digits string, ph []byte, i int, thousands bool) {
		write := func(c byte, pos int) {
			b.WriteByte(c)
			if thousands && pos > 0 && pos%3 == 0 {
				b.WriteByte(',')
			}
		}

		pos := len(ph) - 1 - i
		if i == 0 {
			for j := 0; j < len(digits)-len(ph); j++ {
				write(digits[j], len(digits)-1-j)
			}
		}
		switch j := len(digits) - 1 - pos; {
		case j >= 0:
			write(digits[j], pos)
		case ph[i] == '0':
			write('0', pos)
		case ph[i] == '?':
			// A space for the digit, and for its thousands separator.
			b.WriteByte(' ')
			if thousands && pos > 0 && pos%3 == 0 {
				b.WriteByte(' ')
			}
		}
	}

	// fracEnd is where the decimals shown end: '#' and '?' hide trailing
	// zeros, '0' shows them.
	fracEnd := 0
	frac := d.digits[roleFrac]
	for j := len(frac) - 1; j >= 0; j-- {
		if frac[j] != '0' || sec.digits[roleFrac][j] == '0' {
			fracEnd = j + 1
			break
		}
	}

	var next [roleCount]int
	for _, tok := range sec.tokens {
		switch tok.kind {
		case tokLiteral:
			b.WriteString(tok.text)
		case tokGeneral, tokText:
			b.WriteString(formatGeneral(x))
		case tokPoint:
			if len(sec.digits[roleInt]) == 0 {
				// No placeholder for the integer part: show it anyway.
				b.WriteString(d.digits[roleInt])
			}
			b.WriteByte('.')
		case tokExponent:
			// The sign goes before the exponent's first digit, after any
			// text in between.
			b.WriteString(tok.text)
		case tokSlash:
			if d.hideFraction {
				b.WriteByte(' ')
			} else {
				b.WriteByte('/')
			}
		case tokDenominator:
			if d.hideFraction {
				b.WriteString(strings.Repeat(" ", len(tok.text)))
			} else {
				b.WriteString(tok.text)
			}
		case tokDigit:
			ph, digits := sec.digits[tok.role], d.digits[tok.role]
			i := next[tok.role]
			next[tok.role]++

			if tok.role == roleExp && i == 0 {
				switch {
				case d.expNegative:
					b.WriteByte('-')
				case sec.expPlus:
					b.WriteByte('+')
				}
			}

			switch {
			case d.hideFraction && (tok.role == roleNum || tok.role == roleDen):
				b.WriteByte(' ')
			case tok.role == roleFrac:
				switch {
				case i < fracEnd:
					b.WriteByte(frac[i])
				case tok.ch == '?':
					b.WriteByte(' ')
				}
			case tok.role == roleDen:
				// The denominator is left-aligned.
				switch {
				case i == len(ph)-1 && len(digits) > i:
					b.WriteString(digits[i:])
				case i < len(digits):
					b.WriteByte(digits[i])
				case tok.ch == '?':
					b.WriteByte(' ')
				}
			default:
				writeRight(digits, ph, i, tok.role == roleInt && sec.thousands)
			}
		}
	}
	return b.String()
}

// decimalExponent returns the exponent of x, which is positive, in
// scientific notation once rounded to 15 significant digits.
func decimalExponent(x float64) int {
	exp, _ := strconv.Atoi(strconv.FormatFloat(x, 'e', 14, 64)[17:])
	return exp
}

// decimalDigits rounds x×10^shift, where x is not negative, half away from
// zero to frac decimal places, and returns its integer digits without
// leading zeros ("" if there are none) and its frac fractional digits. Like
// Excel, it first rounds x to 15 significant digits, so that 1.005 rounds
// to 1.01 although the float64 closest to 1.005 is a little below it.
func decimalDigits(x float64, shift, frac int) (intPart, fracPart string) {
	if x == 0 || math.IsInf(x, 0) || math.IsNaN(x) {
		// Callers never pass an infinity or a NaN; never fail if they do.
		return "", strings.Repeat("0", frac)
	}

	// s is "d.dddddddddddddde±dd": the 15 significant digits of x.
	s := strconv.FormatFloat(x, 'e', 14, 64)
	exp, _ := strconv.Atoi(s[17:])
	digits := []byte(s[:1] + s[2:16])
	point := exp + 1 + shift // how many of digits are before the decimal point

	keep := point + frac
	switch {
	case keep < 0:
		return "", strings.Repeat("0", frac)
	case keep < len(digits):
		roundUp := digits[keep] >= '5'
		digits = digits[:keep]
		if roundUp {
			i := len(digits) - 1
			for ; i >= 0 && digits[i] == '9'; i-- {
				digits[i] = '0'
			}
			if i >= 0 {
				digits[i]++
			} else {
				digits = append([]byte{'1'}, digits...)
				point++
			}
		}
	}

	var fracSrc string
	switch {
	case point <= 0:
		fracSrc = strings.Repeat("0", -point) + string(digits)
	case point >= len(digits):
		intPart = string(digits) + strings.Repeat("0", point-len(digits))
	default:
		intPart, fracSrc = string(digits[:point]), string(digits[point:])
	}

	if len(fracSrc) < frac {
		fracSrc += strings.Repeat("0", frac-len(fracSrc))
	}
	return strings.TrimLeft(intPart, "0"), fracSrc[:frac]
}

// formatGeneral renders v as the General format does: up to 15 significant
// digits, in scientific notation only for very large or very small numbers.
func formatGeneral(v float64) string {
	if v == 0 {
		return "0"
	}
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return strconv.FormatFloat(v, 'g', -1, 64)
	}

	v, _ = strconv.ParseFloat(strconv.FormatFloat(v, 'g', 15, 64), 64)
	if a := math.Abs(v); a >= 1e-9 && a < 1e21 {
		return strconv.FormatFloat(v, 'f', -1, 64)
	}
	return strconv.FormatFloat(v, 'E', -1, 64)
}

// formatDate renders t with the first section of nf.
func (f *File) formatDate(nf *numFormat, t time.Time) string {
	if nf == nil || len(nf.sections) == 0 || !nf.sections[0].date {
		return t.Format("2006-01-02 15:04:05")
	}
	return f.formatDateSection(&nf.sections[0], t)
}

// formatDateSection renders t with a date or time section.
func (f *File) formatDateSection(sec *fmtSection, t time.Time) string {
	if sec.elapsed {
		if d := f.elapsedTime(t); d < 0 {
			// A negative elapsed time: Excel shows the opposite one after
			// a minus sign.
			return "-" + f.formatDateSection(sec, f.excelDateTime(-d.Hours()/24))
		}
	}

	loc := sec.locale
	if loc == localeDefault {
		loc = f.locale
	}
	names := f.dateNames(sec)

	// Round to the precision shown, as Excel does: 23:59:59.6 shown as
	// hh:mm:ss is 00:00:00.
	precision := time.Second
	for range sec.fracSeconds {
		precision /= 10
	}
	t = t.Round(precision)

	elapsed := f.elapsedSeconds(t)

	var b strings.Builder
	pad := func(v int64, width int) {
		s := strconv.FormatInt(v, 10)
		for i := len(s); i < width; i++ {
			b.WriteByte('0')
		}
		b.WriteString(s)
	}

	for _, tok := range sec.tokens {
		switch tok.kind {
		case tokLiteral:
			b.WriteString(tok.text)
		case tokGeneral:
			b.WriteString(t.Format("2006-01-02 15:04:05"))
		case tokYear, tokBuddhistYear:
			year := t.Year()
			if tok.kind == tokBuddhistYear {
				year += buddhistEraOffset
			}
			if tok.n <= 2 {
				pad(int64(year%100), 2)
			} else {
				pad(int64(year), 4)
			}
		case tokMonth:
			if tok.n <= 2 {
				pad(int64(t.Month()), tok.n)
			} else {
				b.WriteString(monthName(names, t.Month(), tok.n, sec.genitive))
			}
		case tokDay:
			if tok.n <= 2 {
				pad(int64(t.Day()), tok.n)
			} else {
				b.WriteString(dayName(names, t.Weekday(), tok.n))
			}
		case tokHour:
			h := t.Hour()
			if sec.hour12 {
				if h %= 12; h == 0 {
					h = 12
				}
			}
			pad(int64(h), min(tok.n, 2))
		case tokMinute:
			pad(int64(t.Minute()), min(tok.n, 2))
		case tokSecond:
			pad(int64(t.Second()), min(tok.n, 2))
		case tokFracSecond:
			b.WriteByte('.')
			pad(int64(t.Nanosecond())/int64(precision), tok.n)
		case tokAMPM:
			if sec.system != systemNone && names != nil && names.am != "" {
				// The system's time shows its own markers.
				b.WriteString([...]string{names.am, names.pm}[t.Hour()/12])
			} else {
				b.WriteString(ampm(tok.text, t.Hour() >= 12, sec.locale))
			}
		case tokEra:
			b.WriteString(eraName(t, loc, tok.n))
		case tokEraYear:
			pad(int64(eraYear(t, loc)), min(tok.n, 2))
		case tokDayOfWeek:
			b.WriteString(dayOfWeek(t, loc, tok.n))
		case tokElapsedHours:
			pad(elapsed/3600, tok.n)
		case tokElapsedMinutes:
			pad(elapsed/60, tok.n)
		case tokElapsedSeconds:
			pad(elapsed, tok.n)
		}
	}
	return b.String()
}

// elapsedSeconds returns the whole seconds between the start of the
// workbook's date system and t, for elapsed-time codes such as [h].
func (f *File) elapsedSeconds(t time.Time) int64 {
	return int64(f.elapsedTime(t) / time.Second)
}

// elapsedTime returns the time between the start of the workbook's date
// system and t.
func (f *File) elapsedTime(t time.Time) time.Duration {
	if f.dateSystem1904 {
		return t.Sub(epoch1904)
	}

	elapsed := t.Sub(epoch1899)
	if t.Before(march1900) {
		// excelDateTime shifted these dates by a day for Excel's
		// February 29, 1900; undo it.
		elapsed -= 24 * time.Hour
	}
	return elapsed
}

// dateNames holds the names a language gives to months and days, as
// Windows writes them: months for mmmm, abbrMonths for mmm, and days and
// abbrDays, from Sunday, for dddd and ddd.
type dateNames struct {
	months, abbrMonths [12]string

	// genitiveMonths holds the months as the languages that decline them
	// write them after a day, such as 15 января in Russian. Windows uses
	// them in its long dates. Empty if the language does not decline them.
	genitiveMonths [12]string

	days, abbrDays [7]string

	// am and pm are the markers of the 12-hour clock, if the language has
	// any.
	am, pm string
}

// localeData is what Excel knows of the dates of a language.
type localeData struct {
	names *dateNames

	// longDate and longTime are the codes of the long date and time of the
	// language's system settings, which [$-F800] and [$-F400] stand for.
	longDate, longTime string
}

// localeDataOf returns the dates of a Windows language ID, such as 0x40C
// for French (France), or else of the nearest language it knows: a country
// of the same language and script (localeFallbacks), or the main country of
// the language. It returns nil if it does not know the language.
func localeDataOf(lcid uint16) *localeData {
	data, ok := locales[lcid]
	if !ok {
		data, ok = locales[localeFallbacks[lcid]]
	}
	if !ok {
		// The primary language is in the low 10 bits; 0x400 is its main
		// country, such as 0x40C for French.
		data, ok = locales[0x400|lcid&0x3FF]
	}
	if !ok {
		return nil
	}
	return &data
}

// localeFallbacks maps languages missing from locales to another country of
// the same language and script, where the main country of their primary
// language would be wrong: Serbian shares its primary language, 0x1A, with
// Croatian, whose main country is 0x41A.
var localeFallbacks = map[uint16]uint16{
	0x181A: 0x081A, // Serbian (Latin, Bosnia and Herzegovina)
	0x2C1A: 0x241A, // Serbian (Latin, Montenegro)
	0x1C1A: 0x0C1A, // Serbian (Cyrillic, Bosnia and Herzegovina)
	0x281A: 0x0C1A, // Serbian (Cyrillic, Serbia)
	0x301A: 0x0C1A, // Serbian (Cyrillic, Montenegro)
}

// dateNames returns the names of the months and days of a section: those of
// the language it asks for, or else of the language of the workbook's
// system. It returns nil for English.
//
// The Chinese, Japanese and Korean versions of Excel show mmm and ddd in
// English, and the days of the week of their language with aaa; only the
// formats of their system use the names of their language.
func (f *File) dateNames(sec *fmtSection) *dateNames {
	lcid := sec.lcid
	if lcid == 0 {
		lcid = f.region.lcid
	}
	if sec.system == systemNone && localeOfLCID(uint64(lcid)) != localeDefault {
		return nil
	}
	if data := localeDataOf(lcid); data != nil {
		return data.names
	}
	return nil
}

// monthName renders the month m with an mmm (n = 3), mmmm (4) or mmmmm (5)
// code, in the language of names, or in English if it is nil. A declined
// language writes its months in the genitive in a long date with a day.
func monthName(names *dateNames, m time.Month, n int, genitive bool) string {
	full, abbr := monthNames[m-1], monthNames[m-1][:3]
	if names != nil {
		full, abbr = names.months[m-1], names.abbrMonths[m-1]
		if genitive && names.genitiveMonths[m-1] != "" {
			full = names.genitiveMonths[m-1]
		}
	}

	switch n {
	case 3:
		return abbr
	case 4:
		return full
	}
	// mmmmm: the first letter of the month.
	_, size := utf8.DecodeRuneInString(full)
	return full[:size]
}

// dayName renders the day of the week d with a ddd (n = 3) or dddd (4 or
// more) code, in the language of names, or in English if it is nil.
func dayName(names *dateNames, d time.Weekday, n int) string {
	full, abbr := dayNames[d], dayNames[d][:3]
	if names != nil {
		full, abbr = names.days[d], names.abbrDays[d]
	}
	if n == 3 {
		return abbr
	}
	return full
}

// ampm renders an AM/PM, A/P or 上午/下午 code. AM/PM is in capitals, or in
// the language loc asks for; A/P is in the case it is written in.
func ampm(spelling string, pm bool, loc locale) string {
	i := 0
	if pm {
		i = 1
	}
	switch {
	case spelling == chineseAMPM:
		return asianAMPM[localeChineseSimplified][i]
	case len(spelling) == len("AM/PM"):
		if names, ok := asianAMPM[loc]; ok {
			return names[i]
		}
		return [...]string{"AM", "PM"}[i]
	}

	text := [...]string{"A", "P"}[i]
	if 'a' <= spelling[0] && spelling[0] <= 'z' {
		return strings.ToLower(text)
	}
	return text
}

// japaneseEra returns the era of the Japanese calendar t is in, or false
// before the first one.
func japaneseEra(t time.Time) (era, bool) {
	for i := len(japaneseEras) - 1; i >= 0; i-- {
		if !t.Before(japaneseEras[i].start) {
			return japaneseEras[i], true
		}
	}
	return era{}, false
}

// eraName renders the era code g, gg or ggg (n letters): the era of the
// Japanese calendar, such as R, 令 or 令和, or that of Taiwan's, 民國 or
// 中華民國. Other languages have no era.
func eraName(t time.Time, loc locale, n int) string {
	switch loc {
	case localeJapanese:
		e, ok := japaneseEra(t)
		switch {
		case !ok:
			return ""
		case n == 1:
			return e.initials
		case n == 2:
			r, _ := utf8.DecodeRuneInString(e.name)
			return string(r)
		default:
			return e.name
		}
	case localeChineseTraditional:
		name := "民國"
		if n >= 3 {
			name = "中華民國"
		}
		if t.Year() < 1912 {
			name += "前" // before the republic
		}
		return name
	}
	return ""
}

// eraYear returns the year of t in the era of the calendar of loc: since
// the start of the Japanese era, or of the Republic of China in Taiwan, or
// else the year itself.
func eraYear(t time.Time, loc locale) int {
	switch loc {
	case localeJapanese:
		if e, ok := japaneseEra(t); ok {
			return t.Year() - e.start.Year() + 1
		}
	case localeChineseTraditional:
		if t.Year() < 1912 {
			return 1912 - t.Year()
		}
		return t.Year() - 1911
	}
	return t.Year()
}

// dayOfWeek renders the code aaa or aaaa (n letters): the day of the week
// in the Asian language loc, such as 一 or 星期一 in Chinese, or in English
// as ddd and dddd do in other languages.
func dayOfWeek(t time.Time, loc locale, n int) string {
	names, ok := asianDayNames[loc]
	if !ok {
		name := dayNames[t.Weekday()]
		if n == 3 {
			return name[:3]
		}
		return name
	}
	name := names[t.Weekday()]
	if n == 3 {
		return name
	}
	return asianDayPrefix[loc] + name + asianDaySuffix[loc]
}
