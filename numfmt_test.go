package xls_test

import (
	"math"
	"strings"
	"testing"
	"time"
	"unicode/utf16"

	"github.com/b0r1ssh/go-xls"
)

func formatRecord(ifmt uint16, code string) []byte {
	chars := utf16.Encode([]rune(code))
	body := cat(u16(ifmt), u16(uint16(len(chars))), []byte{0x01})
	for _, c := range chars {
		body = append(body, u16(c)...)
	}
	return record(recFORMAT, body)
}

func formattedNumber(t *testing.T, globals [][]byte, ifmt uint16, v float64) string {
	t.Helper()

	globals = append(globals, xf(0), xf(ifmt))
	f := buildWorkbook(t, globals, [][]byte{record(recNUMBER, cell(0, 0, 1), f64(v))})

	cells := readCells(t, f, testSheet)
	if len(cells) != 1 {
		t.Fatalf("got %d cells, want 1", len(cells))
	}
	return f.FormattedValue(cells[0])
}

func TestXLSFormattedValueBuiltinFormats(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		ifmt uint16
		v    float64
		want string
	}{
		{"General", 0, 1234.5, "1234.5"},
		{"General rounds to 15 digits", 0, 0.1 + 0.2, "0.3"},
		{"0", 1, 1234.5, "1235"},
		{"0.00", 2, 1234.567, "1234.57"},
		{"#,##0", 3, 1234567.4, "1,234,567"},
		{"#,##0.00 negative", 4, -1234.567, "-1,234.57"},
		{"language-dependent currency without FORMAT record", 5, 1234.5, "1234.5"},
		{"0%", 9, 0.125, "13%"},
		{"0.00%", 10, 0.125, "12.50%"},
		{"0.00E+00", 11, 12345, "1.23E+04"},
		{"# ?/?", 12, 1.25, "1 1/4"},
		{"# ??/??", 13, math.Pi, "3  1/7 "},
		{"m/d/yyyy", 14, 45292, "1/1/2024"},
		{"d-mmm-yy", 15, 45292, "1-Jan-24"},
		{"d-mmm", 16, 45292, "1-Jan"},
		{"mmm-yy", 17, 45292, "Jan-24"},
		{"h:mm AM/PM", 18, 45292.75, "6:00 PM"},
		{"h:mm:ss AM/PM", 19, 45292.7512, "6:01:44 PM"},
		{"h:mm", 20, 45292.25, "6:00"},
		{"h:mm:ss", 21, 45292.2512, "6:01:44"},
		{"m/d/yyyy h:mm", 22, 45292.25, "1/1/2024 6:00"},
		{"language-dependent date without FORMAT record", 30, 45292, "1/1/2024"},
		{"#,##0 ;(#,##0) negative", 37, -1234, "(1,234)"},
		{"#,##0.00 ;(#,##0.00)", 39, 1234.5, "1,234.50 "},
		{"accounting", 41, 1234, " 1,234 "},
		{"accounting negative", 41, -1234, " (1,234)"},
		{"accounting zero", 41, 0, " - "},
		{"accounting currency negative", 44, -1234.5, " $(1,234.50)"},
		{"accounting currency zero", 44, 0, " $-   "},
		{"mm:ss", 45, 0.0423, "00:55"},
		{"[h]:mm:ss", 46, 1.5, "36:00:00"},
		{"mm:ss.0", 47, 0.0423, "00:54.7"},
		{"##0.0E+0", 48, 12345, "12.3E+3"},
		{"@", 49, 12.5, "12.5"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := formattedNumber(t, nil, tt.ifmt, tt.v); got != tt.want {
				t.Fatalf("FormattedValue() = %q, want %q", got, tt.want)
			}
		})
	}

	t.Run("FORMAT record replaces a built-in format", func(t *testing.T) {
		t.Parallel()

		globals := [][]byte{formatRecord(5, `#,##0 "€";-#,##0 "€"`)}
		if got, want := formattedNumber(t, globals, 5, -1234.5), "-1,235 €"; got != want {
			t.Fatalf("FormattedValue() = %q, want %q", got, want)
		}
	})
}

func TestXLSFormattedValueNumbers(t *testing.T) {
	t.Parallel()

	tests := []struct {
		code string
		v    float64
		want string
	}{
		// Digit placeholders.
		{"00000", 123, "00123"},
		{"#", 0, ""},
		{"#.##", 1.5, "1.5"},
		{"#.##", 0.5, ".5"},
		{"0.###", 1.5, "1.5"},
		{"0.0?", 1.5, "1.5 "},
		{"??0.0", 1.5, "  1.5"},
		{"0.", 5, "5."},
		{".00", 0.5, ".50"},
		{".00", 12.5, "12.50"},
		{"000-00-0000", 123456789, "123-45-6789"},
		{"0", 1e20, "100000000000000000000"},

		// Rounding: half away from zero, on 15 significant digits.
		{"0", 2.5, "3"},
		{"0", -2.5, "-3"},
		{"0.00", 1.005, "1.01"},
		{"0.0", 0.05, "0.1"},
		{"0.00", 0.004, "0.00"},
		{"#,##0", 999.5, "1,000"},
		{"#,##0", -0.4, "-0"},

		// Thousands and scaling.
		{"#,##0", 1234567890123, "1,234,567,890,123"},
		{"0,000", 5, "0,005"},
		{"0,", 1234567, "1235"},
		{"0.0,,", 1234567, "1.2"},
		{`#,##0,"K"`, 1234567, "1,235K"},

		// Percentages.
		{"0.0%", 0.125, "12.5%"},
		{"0%%", 0.01, "100%%"},
		{`0"%"`, 5, "5%"},

		// Currencies and literals.
		{"#,##0.00 €", 1234.5, "1,234.50 €"},
		{"#,##0.00 [$€-40C]", 1234.5, "1,234.50 €"},
		{"[$$-409]#,##0.00", 1234.5, "$1,234.50"},
		{"[$-409]0.00", 1.5, "1.50"},
		{`"$"#,##0.00`, -1234.5, "-$1,234.50"},
		{`0 "units"`, 12, "12 units"},
		{`0.00\x`, 5, "5.00x"},
		{`"a;b"0`, 1, "a;b1"},
		{`\;0`, 1, ";1"},
		{`"unclosed`, 1, "unclosed"},
		{"[Red]0.00", 1, "1.00"},
		{"_(0_)", 5, " 5 "},
		{"*-0", 5, "5"},
		{"[unclosed0", 1, "[unclosed1"},

		// Sections.
		{"#,##0.00;[Red]-#,##0.00", -5, "-5.00"},
		{"#,##0.00;(#,##0.00)", -5, "(5.00)"},
		{"#,##0.00;(#,##0.00)", 5, "5.00"},
		{"#,##0.00 [$€-40C];(#,##0.00 [$€-40C])", -1234.5, "(1,234.50 €)"},
		{`0;-0;"zero"`, 0, "zero"},
		{`0.00;;"zero"`, -3, ""},
		{";;;", 5, ""},
		{"0;yyyy", -1, "-1"},

		// General.
		{"General", 1234.5, "1234.5"},
		{`General" units"`, 12, "12 units"},
		{"General", 1e21, "1E+21"},
		{"General", 1.5e-10, "1.5E-10"},
		{"General", 1.5e-7, "0.00000015"},
		{"General", 123456789012345678, "123456789012346000"},
		{"@", 12, "12"},
		{"", 12, "12"},
		{"0", math.NaN(), "NaN"},
		{strings.Repeat("%", 160), -217.5, "-217.5"},
		{"?/8", 1e308, "1E+308"},
		{"# ?/?", 1e308, "1" + strings.Repeat("0", 308) + "    "},

		{`@" units"`, 12, "12"},
		{"0.00;@", -3, "-3.00"},

		// Scientific notation.
		{"0.00E+00", 12345, "1.23E+04"},
		{"0.00E+00", 0.000123, "1.23E-04"},
		{"0.00E+00", 0, "0.00E+00"},
		{"0.00E+00", -12345, "-1.23E+04"},
		{"0.00E+00", 9.999, "1.00E+01"},
		{"0.00E+00", 1e100, "1.00E+100"},
		{"0.00e+00", 12345, "1.23e+04"},
		{"0.0E-0", 12345, "1.2E4"},
		{"0.0E-0", 0.0123, "1.2E-2"},
		{"0.0E+#", 1, "1.0E+0"},
		{"##0.0E+0", 12345, "12.3E+3"},
		{"##0.0E+0", 0.0123, "12.3E-3"},
		{"##0.0E+0", 1, "1.0E+0"},
		{"##0.0E+0", 123456, "123.5E+3"},
		{"##0.0E+0", 999999, "1.0E+6"},
		{"00.0E+0", 12345, "01.2E+4"},
		{".00E+00", 12345, ".12E+05"},
		{`0.00E+00" m"`, 12345, "1.23E+04 m"},
		{"0.0E+", 12345, "12345"},

		// Fractions.
		{"# ?/?", 1.25, "1 1/4"},
		{"# ?/?", 0.5, " 1/2"},
		{"# ?/?", 1, "1    "},
		{"# ?/?", 0, "0    "},
		{"# ?/?", 0.999, "1    "},
		{"# ?/?", -1.25, "-1 1/4"},
		{"# ?/?", math.Pi - 3, " 1/7"},
		{"# ???/???", math.Pi, "3  16/113"},
		{"0 ?/?", 0.5, "0 1/2"},
		{"#,##0 ?/?", 1234.5, "1,234 1/2"},
		{"# ?/8", 1.3, "1 2/8"},
		{"# ??/100", 1.257, "1 26/100"},
		{"# ?/8", 2, "2    "},
		{"# ?/??", 0.5, " 1/2 "},
		{"# ?/#0", 0.5, " 1/2"},
		{"?/?", 1.25, "5/4"},
		{"?/?", 0, "0/1"},
		{"?/?", 0.999, "1/1"},
		{"??/??", math.Pi, "22/7 "},
		{"# ?/?", 0.7, " 2/3"},
		{"# ?/?", 0.94, "1    "},
		{"# ??/??", 1.03, "1  1/33"},
		{"# ??/??", 0.93, " 40/43"},
		{"?/8", 1.3, "10/8"},
		{"# ? / ?", 0.5, " 1 / 2"},
		{"# ?/1234567890", 0.5, "0.5"},
		{"0 km/h", 12, "0 k1/0"},
		{"# ?/", 0.5, "0.5"},
		{"/0", 5, "/5"},
		{"#.0 ?/?", 0.5, ".5  / "}, // after a decimal point, '?' are decimals and '/' text

		// Conditions.
		{"[>100]0;0.00", 150, "150"},
		{"[>100]0;0.00", 50, "50.00"},
		{"[>100]0;0.00", -5, "-5.00"},
		{"[>=0]0.00;0", -5, "5"},
		{"[<=9999999]###-####;(###) ###-####", 5551234, "555-1234"},
		{"[<=9999999]###-####;(###) ###-####", 8005551234, "(800) 555-1234"},
		{`[>=1000000]0.0,,"M";[>=1000]0.0,"K";0`, 2500000, "2.5M"},
		{`[>=1000000]0.0,,"M";[>=1000]0.0,"K";0`, 2500, "2.5K"},
		{`[>=1000000]0.0,,"M";[>=1000]0.0,"K";0`, 25, "25"},
		{`[>=1000000]0.0,,"M";[>=1000]0.0,"K";0`, -5000, "-5000"},
		{`[<0]"neg "0;"pos "0`, -5, "neg 5"},
		{`[<0]"neg "0;"pos "0`, 5, "pos 5"},
		{`[=1]"one";0`, 1, "one"},
		{`[=1]"one";0`, 2, "2"},
		{`[<>1]"other";0`, 2, "other"},
		{`[>100]0;[<-100]0.00`, 50, "50"},
		{`[>100]0;[<-100]0.00;"mid"`, 50, "mid"},
		{`0;[<-100]"low"`, -500, "low"},
		{`0;[<-100]"low"`, -5, "-5"},
		{"[>100]0", 50, "50"},
		{"[>abc]0.0", 5, "5.0"},
		{"[Red][>100]0;[Blue]0.00", 150, "150"},
		// A single section with a condition: the other numbers are General.
		{`[<10]#" Wow"`, 1.5, "2 Wow"},
		{`[<10]#" Wow"`, 10, "10"},
		{`[=10]#" Wow"`, 11, "11"},
		{`[<-10]#" Wow"`, -11, "-11 Wow"},
		{`[>-10]#" Big"`, -9, "-9 Big"},

		// ! shows the next character as \ does.
		{"0!%", 5, "5%"},
		{`0.0!"`, 5, `5.0"`},
		{"0!", 5, "5!"},

		// Scientific notation, as Excel shows it.
		{"0000.0000E-0", 123456.789, "0012.3457E4"},
		{"0000000.0000E+0", 123456.789, "0123456.7890E+0"},
		{"#,e-#", 123456.789, "1e5"},
		{"#%e+#", 123456.789, "1%e+5"},
		{`#.#"|"e+"|"#`, 123456.789, "1.2|e|+5"},
		{`#.#"|"e+"|"????`, 1.2345678e142, "1.2|e|+ 142"},
		{"?,?????????", 1234567, "    1,234,567"},
		{"?,??????.????E-?", 123456.789, "  123,456.789 E0"},
	}

	for _, tt := range tests {
		t.Run(tt.code, func(t *testing.T) {
			t.Parallel()

			if got := formattedNumber(t, [][]byte{formatRecord(164, tt.code)}, 164, tt.v); got != tt.want {
				t.Fatalf("FormattedValue(%v) = %q, want %q", tt.v, got, tt.want)
			}
		})
	}
}

func TestXLSFormattedValueDates(t *testing.T) {
	t.Parallel()

	const (
		day      = 45292 // 2024-01-01, a Monday
		evening  = day + 0.75
		datemode = recDATEMODE
	)

	tests := []struct {
		code string
		v    float64
		want string
	}{
		{"dd/mm/yyyy", day, "01/01/2024"},
		{"m/d/yyyy", day, "1/1/2024"},
		{"d mmmm yyyy", day, "1 January 2024"},
		{"dddd d mmm yy", day, "Monday 1 Jan 24"},
		{"dddd d mmmm yyyy", day, "Monday 1 January 2024"},
		{"ddd", day, "Mon"},
		{"mmmmm", day, "J"},
		{"yy", day, "24"},
		{"y", day, "24"},
		{"yyy", day, "2024"},
		{"e/m/d", day, "2024/1/1"},
		{"[$-409]mmmm d, yyyy", day, "January 1, 2024"},
		{`yyyy"年"m"月"d"日"`, day, "2024年1月1日"},
		{`dd\.mm\.yyyy`, day, "01.01.2024"},
		{"yyyy-mm-dd hh:mm:ss", day + 0.5, "2024-01-01 12:00:00"},
		{"h:mm AM/PM", evening, "6:00 PM"},
		{"h:mm AM/PM", day, "12:00 AM"},
		{"h:mm am/pm", day + 0.25, "6:00 AM"},
		{"h:mm A/P", evening, "6:00 P"},
		{"h:mm a/p", evening, "6:00 p"},
		{"h:mm", 0.4166666, "10:00"},
		{"hh:mm:ss", 0.999999, "00:00:00"},
		{"mm:ss.00", 0.04236, "00:59.90"},
		{"[h]:mm", 1.5, "36:00"},
		{"[mm]:ss", 0.0423, "60:55"},
		{"[ss]", 1, "86400"},
		{"[h]", 59.5, "1428"},
		{"[h]", 61, "1464"},
		{"h:mm;@", evening, "18:00"},
		{"[h]:mm:ss", -0.5, "-12:00:00"},
		{"[s].000", -7384.0 / 86400, "-7384.000"},
		{`s" secs and "[m]" mins"`, -7384.0 / 86400, "-4 secs and 123 mins"},
		{`"It was "[h]" [yes, "h"] hours and "mm:ss`, 3.14159, "It was 75 [yes, 75] hours and 23:53"},
		{`[s]" [yes, "ss"] seconds"`, 3.14159, "271433 [yes, 271433] seconds"},
		{`s:m" @ hour "[hh]`, 3.14159, "53:23 @ hour 75"},
		{"ss mm/dd", day, "00 01/01"},
		{"s:m [m]", 0.0423, "55:60 60"},
		{"[Red]dd/mm/yy", day, "01/01/24"},
		{"dd/mm/yy at", day, "01/01/24 at"},
		{"dd.mm.", day, "01.01."},
	}

	for _, tt := range tests {
		t.Run(tt.code, func(t *testing.T) {
			t.Parallel()

			if got := formattedNumber(t, [][]byte{formatRecord(164, tt.code)}, 164, tt.v); got != tt.want {
				t.Fatalf("FormattedValue(%v) = %q, want %q", tt.v, got, tt.want)
			}
		})
	}

	t.Run("1904 date system", func(t *testing.T) {
		t.Parallel()

		globals := [][]byte{record(datemode, u16(1)), formatRecord(164, "[h]:mm yyyy-mm-dd")}
		if got, want := formattedNumber(t, globals, 164, 1.5), "36:00 1904-01-02"; got != want {
			t.Fatalf("FormattedValue() = %q, want %q", got, want)
		}
	})
}

func TestXLSFormattedValueAsian(t *testing.T) {
	t.Parallel()

	const (
		day       = 45306 // 2024-01-15, a Monday
		afternoon = day + 13.0/24
	)

	country := func(ui, system uint16) []byte {
		return record(recCOUNTRY, u16(ui), u16(system))
	}

	t.Run("built-in formats", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name    string
			country []byte
			ifmt    uint16
			v       float64
			want    string
		}{
			{"Simplified Chinese date", country(86, 86), 31, day, "2024年1月15日"},
			{"Simplified Chinese month", country(86, 86), 57, day, "2024年1月"},
			{"Simplified Chinese time", country(86, 86), 34, afternoon, "下午1时00分"},
			{"Simplified Chinese numeric date", country(86, 86), 30, day, "1-15-24"},
			{"Simplified Chinese short date", country(86, 86), 14, day, "2024/1/15"},
			{"Simplified Chinese date and time", country(86, 86), 22, afternoon, "2024-1-15 13:00"},
			{"Traditional Chinese short date", country(886, 886), 14, day, "2024/1/15"},
			{"Traditional Chinese 12-hour time", country(886, 886), 18, afternoon, "01:00 PM"},
			{"Traditional Chinese 24-hour time", country(886, 886), 20, day + 9.0/24, "09:00"},
			{"Traditional Chinese date and time", country(886, 886), 22, afternoon, "2024/1/15 13:00"},
			{"Japanese short date", country(81, 81), 14, day, "2024/1/15"},
			{"Japanese date and time", country(81, 81), 22, afternoon, "2024/1/15 13:00"},
			{"Korean short date", country(82, 82), 14, day, "2024-01-15"},
			{"Korean date and time", country(82, 82), 22, afternoon, "2024-01-15 13:00"},
			{"Traditional Chinese date", country(886, 886), 27, day, "113/1/15"},
			{"Traditional Chinese time", country(886, 886), 53, afternoon, "下午01時00分00秒"},
			{"Japanese era", country(81, 81), 27, day, "R6.1.15"},
			{"Japanese era in full", country(81, 81), 58, day, "令和6年1月15日"},
			{"Korean date", country(82, 82), 31, day, "2024년 01월 15일"},
			{"system country first", country(1, 81), 27, day, "R6.1.15"},
			{"Excel's country next", country(81, 33), 27, day, "R6.1.15"},
			{"other country", country(33, 33), 31, day, "15/01/2024"},
			{"no country", nil, 55, day, "1/15/2024"},
			{"short COUNTRY record", record(recCOUNTRY, u16(86)), 31, day, "1/15/2024"},
			{"FORMAT record first", country(86, 86), 31, day, "15/01/2024"},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				var globals [][]byte
				if tt.country != nil {
					globals = append(globals, tt.country)
				}
				if tt.name == "FORMAT record first" {
					globals = append(globals, formatRecord(tt.ifmt, "dd/mm/yyyy"))
				}
				globals = append(globals, xf(0), xf(tt.ifmt))
				f := buildWorkbook(t, globals, [][]byte{record(recNUMBER, cell(0, 0, 1), f64(tt.v))})

				cells := readCells(t, f, testSheet)
				if len(cells) != 1 {
					t.Fatalf("got %d cells, want 1", len(cells))
				}
				if cells[0].Type != xls.TypeDate {
					t.Errorf("Type = %v, want TypeDate", cells[0].Type)
				}
				if got := f.FormattedValue(cells[0]); got != tt.want {
					t.Fatalf("FormattedValue() = %q, want %q", got, tt.want)
				}
			})
		}
	})

	t.Run("format codes", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			code string
			v    float64
			want string
		}{
			{`上午/下午h"时"mm"分"`, 45000.6, "下午2时24分"},
			{"上午/下午h:mm", 45000 + (9*60+5)/1440.0, "上午9:05"},
			{"yyyy/m/d 上午/下午h:mm", 45000.6, "2023/3/15 下午2:24"},
			{"[$-804]h:mm AM/PM", afternoon, "1:00 下午"},
			{"[$-411]AM/PM h:mm", afternoon, "午後 1:00"},
			{"[$-412]AM/PM h:mm", day + 0.25, "오전 6:00"},
			{"[$-804]aaaa", day, "星期一"},
			{"[$-804]aaa", day, "一"},
			{"[$-404]aaaa", day, "星期一"},
			{"[$-411]aaaa", day, "月曜日"},
			{"[$-411]aaa", day, "月"},
			{"[$-412]aaaa", day, "월요일"},
			{"aaaa", day, "Monday"},
			{"aaa", day, "Mon"},
			{`[$-411]ggge"年"m"月"d"日"`, day, "令和6年1月15日"},
			{"[$-411]gge", day, "令6"},
			{"[$-411]ge", 32515, "S64"}, // 1989-01-07, the last day of Showa
			{"[$-411]ge", 32516, "H1"},  // 1989-01-08
			{"[$-411]ge", 1, "M33"},     // 1900-01-01
			{"[$-411]gee", day, "R06"},
			{"[$-411]ge", -30000, "1817"}, // before the Japanese eras
			{"[$-404]ggge", day, "中華民國113"},
			{"[$-404]gge", day, "民國113"},
			{"[$-404]gge", 1, "民國前12"}, // 1900
			{"[$-1010404]e/m/d", day, "113/1/15"},
			{"ge yyyy", day, "2024 2024"},
			{"[$-804]e", day, "2024"},
			{"[$-x-sysdate]dddd", day, "Monday, January 15, 2024"},
			{"[$-zz]yyyy", day, "2024"},
			{"bbbb", day, "2567"},
			{"bb", day, "67"},
			{"b", day, "67"},
			{"BBBB", day, "2567"},
			{`"Year "bbbb`, day, "Year 2567"},
			{"[$-41E]bbbb/mm/dd", day, "2567/01/15"},
			{"[$-41E]d/m/bb", day, "15/1/67"},
			{`0\b`, day, "45306b"},
			{`0"b"`, day, "45306b"},
		}

		for _, tt := range tests {
			t.Run(tt.code, func(t *testing.T) {
				t.Parallel()

				if got := formattedNumber(t, [][]byte{formatRecord(164, tt.code)}, 164, tt.v); got != tt.want {
					t.Fatalf("FormattedValue(%v) = %q, want %q", tt.v, got, tt.want)
				}
			})
		}
	})

	t.Run("language of the workbook", func(t *testing.T) {
		t.Parallel()

		globals := [][]byte{country(81, 81), formatRecord(164, "ggge aaaa")}
		if got, want := formattedNumber(t, globals, 164, day), "令和6 月曜日"; got != want {
			t.Fatalf("FormattedValue() = %q, want %q", got, want)
		}

		// The language of the format wins.
		globals = [][]byte{country(81, 81), formatRecord(164, "[$-804]aaaa")}
		if got, want := formattedNumber(t, globals, 164, day), "星期一"; got != want {
			t.Fatalf("FormattedValue() = %q, want %q", got, want)
		}
	})
}

func TestXLSFormattedValueLanguages(t *testing.T) {
	t.Parallel()

	const (
		day       = 45306 // 2024-01-15, a Monday
		march     = 45366 // 2024-03-15
		afternoon = day + 13.0/24
	)

	country := func(c uint16) []byte {
		return record(recCOUNTRY, u16(c), u16(c))
	}

	tests := []struct {
		name    string
		country []byte
		code    string
		v       float64
		want    string
	}{
		{"French", nil, "[$-40C]d mmmm yyyy", day, "15 janvier 2024"},
		{"French abbreviations", nil, "[$-40C]ddd d mmm", day, "lun. 15 janv."},
		{"French day", nil, "[$-40C]dddd", day, "lundi"},
		{"French first letter", nil, "[$-40C]mmmmm", day, "j"},
		{"currency and French", nil, "[$€-40C]mmmm", day, "€janvier"},
		{"German", nil, "[$-407]mmm", march, "Mrz"},
		{"Austrian German", nil, "[$-C07]mmmm", day, "Jänner"},
		{"main country of the language", nil, "[$-7C0C]mmmm", day, "janvier"},
		{"unknown language", nil, "[$-9999]mmmm", day, "January"},
		{"Russian, not declined", nil, "[$-419]d mmmm", day, "15 Январь"},
		{"language of the system", country(33), "dddd d mmmm", day, "lundi 15 janvier"},
		{"German system", country(49), "d-mmm-yy", march, "15-Mrz-24"},
		{"English asked for", country(33), "[$-409]mmmm", day, "January"},
		{"Japanese system", country(81), "mmm ddd", day, "Jan Mon"},
		{"Japanese asked for", nil, "[$-411]mmmm", day, "January"},
		{"long date", nil, "[$-F800]dddd, mmmm dd, yyyy", day, "Monday, January 15, 2024"},
		{"French long date", country(33), "[$-F800]dddd, mmmm dd, yyyy", day, "lundi 15 janvier 2024"},
		{"British long date", country(44), "[$-F800]dddd, mmmm dd, yyyy", day, "15 January 2024"},
		{"German long date", country(49), "[$-F800]dddd, mmmm dd, yyyy", day, "Montag, 15. Januar 2024"},
		{"Japanese long date", country(81), "[$-F800]dddd, mmmm dd, yyyy", day, "2024年1月15日"},
		{"Korean long date", country(82), "[$-F800]dddd, mmmm dd, yyyy", day, "2024년 1월 15일 월요일"},
		{"Russian long date", nil, "[$-FC19]dd mmmm yyyy", day, "15 января 2024 г."},
		{"Thai long date", nil, "[$-FC1E]dd mmmm yyyy", day, "15 มกราคม 2567"},
		{"Hijri long date", nil, "[$-FC01]dd/mm/yyyy", day, "15/01/2024"},
		{"Kazakh", nil, "[$-43F]mmmm", day, "қаңтар"},
		{"Welsh", nil, "[$-452]mmmm", day, "Ionawr"},
		{"Serbian Cyrillic", nil, "[$-281A]mmmm", day, "јануар"},
		{"Croatian", nil, "[$-41A]mmmm", day, "siječanj"},
		{"long date without a language", country(66), "[$-F800]dddd, mmmm dd, yyyy", day, "Monday, January 15, 2024"},
		{"long time", nil, "[$-F400]h:mm:ss AM/PM", afternoon, "1:00:00 PM"},
		{"French long time", country(33), "[$-F400]h:mm:ss AM/PM", afternoon, "13:00:00"},
		{"Italian long time", country(39), "[$-F400]h:mm:ss AM/PM", afternoon, "13.00.00"},
		{"Greek long time", country(30), "[$-F400]h:mm:ss AM/PM", afternoon, "1:00:00 μμ"},
		{"Taiwanese long time", country(886), "[$-F400]h:mm:ss AM/PM", afternoon, "下午 01:00:00"},
		{"system time tag", country(33), "[$-x-systime]h:mm:ss AM/PM", afternoon, "13:00:00"},
		{"system date tag", country(33), "[$-x-sysdate]dddd, mmmm dd, yyyy", day, "lundi 15 janvier 2024"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var globals [][]byte
			if tt.country != nil {
				globals = append(globals, tt.country)
			}
			globals = append(globals, formatRecord(164, tt.code))
			if got := formattedNumber(t, globals, 164, tt.v); got != tt.want {
				t.Fatalf("FormattedValue(%q) = %q, want %q", tt.code, got, tt.want)
			}
		})
	}
}

func TestXLSFormattedValueRegional(t *testing.T) {
	t.Parallel()

	const (
		morning = 45306 + (9*60+5)/1440.0 // 2024-01-15 09:05
		evening = 45306 + 18.0/24         // 2024-01-15 18:00
	)

	country := func(ui, system uint16) [][]byte {
		return [][]byte{record(recCOUNTRY, u16(ui), u16(system))}
	}

	tests := []struct {
		name    string
		globals [][]byte
		ifmt    uint16
		v       float64
		want    string
	}{
		{"United States short date", country(1, 1), 14, morning, "1/15/2024"},
		{"United States time", country(1, 1), 21, morning, "9:05:00"},
		{"United States date and time", country(1, 1), 22, morning, "1/15/2024 9:05"},
		{"France short date", country(33, 33), 14, morning, "15/01/2024"},
		{"France time", country(33, 33), 20, morning, "09:05"},
		{"France date and time", country(33, 33), 22, morning, "15/01/2024 09:05"},
		{"France 12-hour time", country(33, 33), 18, evening, "6:00 PM"},
		{"France day and month", country(33, 33), 16, morning, "15-janv."},
		{"Germany short date", country(49, 49), 14, morning, "15.01.2024"},
		{"Germany date", country(49, 49), 15, morning, "15. Jan 24"},
		{"Germany month", country(49, 49), 17, morning, "Jan 24"},
		{"United Kingdom date", country(44, 44), 15, morning, "15-Jan-24"},
		{"Netherlands short date", country(31, 31), 14, morning, "15-1-2024"},
		{"Sweden short date", country(46, 46), 14, morning, "2024-01-15"},
		{"Hungary short date", country(36, 36), 14, morning, "2024.01.15"},
		{"Brazil date", country(55, 55), 15, morning, "15/jan/24"},
		{"Mexico 12-hour time", country(52, 52), 19, morning, "09:05:00 AM"},
		{"Korea date", country(82, 82), 15, morning, "15-Jan-24"},
		{"system country first", country(44, 1), 14, morning, "1/15/2024"},
		{"Excel's country next", country(33, 999), 14, morning, "15/01/2024"},
		{"Canada", country(2, 2), 14, morning, "1/15/2024"},
		{"no country", nil, 14, morning, "1/15/2024"},
		{"language-dependent date", country(33, 33), 30, morning, "15/01/2024"},
		{"FORMAT record first", append(country(33, 33), formatRecord(14, "yyyy")), 14, morning, "2024"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := formattedNumber(t, tt.globals, tt.ifmt, tt.v); got != tt.want {
				t.Fatalf("FormattedValue() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestXLSFormattedValueCellTypes(t *testing.T) {
	t.Parallel()

	f := buildWorkbook(t, [][]byte{xf(0)}, [][]byte{
		record(recLABEL, cell(0, 0, 0), u16(2), []byte{0}, []byte("hi")),
		record(recBOOLERR, cell(0, 1, 0), []byte{1, 0}),
		record(recBOOLERR, cell(0, 2, 0), []byte{0, 0}),
		record(recBOOLERR, cell(0, 3, 0), []byte{0x07, 1}),
		record(recBLANK, cell(0, 4, 0)),
		record(recNUMBER, cell(0, 5, 7), f64(1.5)),
	})

	want := []string{"hi", "TRUE", "FALSE", "#DIV/0!", "", "1.5"}
	cells := readCells(t, f, testSheet)
	if len(cells) != len(want) {
		t.Fatalf("got %d cells, want %d", len(cells), len(want))
	}

	for i, c := range cells {
		if got := f.FormattedValue(c); got != want[i] {
			t.Errorf("FormattedValue(%s) = %q, want %q", c.Column, got, want[i])
		}
	}

	t.Run("date cell without a date format", func(t *testing.T) {
		t.Parallel()

		c := xls.Cell{Column: "A", Type: xls.TypeDate, Value: time.Date(2024, time.January, 2, 3, 4, 5, 0, time.UTC)}
		if got, want := f.FormattedValue(c), "2024-01-02 03:04:05"; got != want {
			t.Fatalf("FormattedValue() = %q, want %q", got, want)
		}
	})
}

func TestXLSFormattedValueTestdata(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		want []string
	}{
		{"number.xls", []string{"1.00"}},
		{"pourcentage.xls", []string{"1.00%"}},
		{"date.xls", []string{"01/01/1901", "mardi 1 janvier 1901", "1 janvier 1901"}},
		{"hour.xls", []string{"01:00:00"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			f := openFile(t, tt.name)
			cells := readCells(t, f, "Sheet 1")
			if len(cells) != len(tt.want) {
				t.Fatalf("got %d cells, want %d", len(cells), len(tt.want))
			}

			for i, c := range cells {
				if got := f.FormattedValue(c); got != tt.want[i] {
					t.Errorf("FormattedValue(%s) = %q, want %q", c.Column, got, tt.want[i])
				}
			}
		})
	}
}

func TestXLSFormattedValueText(t *testing.T) {
	t.Parallel()

	tests := []struct {
		code string
		want string
	}{
		{`@" kg"`, "hi kg"},
		{`"["@"]"`, "[hi]"},
		{`0.00;@`, "hi"},
		{`0;-0;0;"text: "@`, "text: hi"},
		{`0;-0;0;"no text"`, "no text"},
		{`0;-0;0;General`, "hi"},
		{";;;", ""},
		{"0.00", "hi"},
		{"0;-0", "hi"},
		{`_(@_)`, " hi "},
	}

	for _, tt := range tests {
		t.Run(tt.code, func(t *testing.T) {
			t.Parallel()

			f := buildWorkbook(t, [][]byte{formatRecord(164, tt.code), xf(0), xf(164)}, [][]byte{
				record(recLABEL, cell(0, 0, 1), u16(2), []byte{0}, []byte("hi")),
			})

			cells := readCells(t, f, testSheet)
			if len(cells) != 1 {
				t.Fatalf("got %d cells, want 1", len(cells))
			}
			if got := f.FormattedValue(cells[0]); got != tt.want {
				t.Fatalf("FormattedValue() = %q, want %q", got, tt.want)
			}
		})
	}

	t.Run("every kind of text record", func(t *testing.T) {
		t.Parallel()

		globals := [][]byte{
			formatRecord(164, `@" kg"`), xf(0), xf(164),
			record(recSST, u32(1), u32(1), u16(2), []byte{0}, []byte("hi")),
		}
		f := buildWorkbook(t, globals, [][]byte{
			record(recLABELSST, cell(0, 0, 1), u32(0)),
			record(recLABEL, cell(1, 0, 1), u16(2), []byte{0}, []byte("hi")),
			record(recRSTRING, cell(2, 0, 1), u16(2), []byte{0}, []byte("hi"), u16(0)),
			record(recFORMULA, cell(3, 0, 1), formulaResult(0, 0)),
			record(recSTRING, u16(2), []byte{0}, []byte("hi")),
		})

		cells := readCells(t, f, testSheet)
		if len(cells) != 4 {
			t.Fatalf("got %d cells, want 4", len(cells))
		}
		for i, c := range cells {
			if got, want := f.FormattedValue(c), "hi kg"; got != want {
				t.Errorf("cell %d: FormattedValue() = %q, want %q", i, got, want)
			}
		}
	})
}

// FuzzFormattedValue checks that no format code makes FormattedValue panic
// or return text out of proportion with the code: format codes come from
// the workbook, which may not be trusted. Each character of a code can show
// the whole number, as '@' does, so the text may be a few dozen times longer
// than the code, but no more.
func FuzzFormattedValue(f *testing.F) {
	for _, code := range []string{
		"00000", "#,##0.00 [$€-40C];[Red]-#,##0.00", `0;-0;"zero";@`, "0.0,,%",
		"dddd d mmmm yyyy h:mm:ss.000 AM/PM", "[h]:mm:ss", "[>100]0", `_("$"* #,##0_)`,
		"##0.0E+0", "# ??/??", "?/8", `[<=9999999]###-####;(###) ###-####`, `0;-0;0;"text "@`,
		`[$-411]ggge"年"m"月"d"日"`, "上午/下午h:mm", "[$-804]aaaa", "[$-404]e/m/d", "bbbb/mm/dd", "0!%", "[s].000",
		`#.#"|"e+"|"#`, `[<10]#" Wow"`, "[$-40C]ddd d mmmmm", "[$-FC19]dd mmmm;[$-F400]h:mm:ss AM/PM",
	} {
		f.Add(code, 1234.5)
		f.Add(code, -0.001)
	}

	f.Fuzz(func(t *testing.T, code string, v float64) {
		if len(code) > 200 {
			return
		}

		got := formattedNumber(t, [][]byte{formatRecord(164, code)}, 164, v)
		if limit := 32*len(code) + 400; len(got) > limit {
			t.Fatalf("FormattedValue(%v) with %q is %d bytes long, more than %d", v, code, len(got), limit)
		}
	})
}
