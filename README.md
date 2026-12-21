# go-xls

[![CI](https://github.com/b0r1ssh/go-xls/actions/workflows/go-test.yml/badge.svg)](https://github.com/b0r1ssh/go-xls/actions/workflows/go-test.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/b0r1ssh/go-xls.svg)](https://pkg.go.dev/github.com/b0r1ssh/go-xls)
[![codecov](https://codecov.io/gh/b0r1ssh/go-xls/graph/badge.svg?token=4PCHLI2CGJ)](https://codecov.io/gh/b0r1ssh/go-xls)

A small Go package for reading legacy Microsoft Excel `.xls` (BIFF8)
workbooks. It lists worksheet names and streams each sheet's rows as an
iterator without loading the whole sheet into memory.

## Features

- Open workbooks from a file path or any `io.ReaderAt`
- List the names of a workbook's visible worksheets
- Stream rows of a sheet as an `iter.Seq[Row]` iterator as they are parsed,
  instead of buffering the whole sheet
- String, numeric, date, boolean, and error cell values, including cached
  results from formulas and strings stored as shared, inline, or rich-text
  records, with spreadsheet-style column labels (`A`, `B`, ..., `AA`, ...)
- Explicitly blank cells recorded by Excel are returned as `TypeBlank` cells
- Each `Row` reports `FirstCol`/`LastCol`, the 0-based column range Excel
  recorded as having data, even if some of those columns are empty
- The text Excel displays for a cell, with its number format applied
  (`00123`, `12.5%`, `1,234.50 €`, `01/02/2024`), through `File.FormattedValue`
- Workbooks encrypted with a password to open, through `xls.WithPassword`

## Installation

```sh
go get github.com/b0r1ssh/go-xls
```

## Usage

```go
package main

import (
	"fmt"
	"log"

	"github.com/b0r1ssh/go-xls"
)

func main() {
	f, err := xls.OpenFile("report.xls")
	if err != nil {
		log.Fatal(err)
	}

	for _, name := range f.SheetNames() {
		fmt.Println("sheet:", name)
	}

	for row := range f.ReadRows(f.SheetNames()[0]) {
		if row.Error != nil {
			log.Fatal(row.Error)
		}

		for _, cell := range row.Cells {
			fmt.Printf("%s%d = %v\n", cell.Column, row.Index+1, cell.Value)
		}
	}
}
```

`Row.Cells` includes cells that Excel explicitly recorded as blank. Those
cells have `TypeBlank` and a `nil` value. Empty positions with no cell record
are omitted. Use `Row.FirstCol` and `Row.LastCol` to know the full column
range Excel recorded for the row instead of inferring it from `Cells`:

```go
for row := range f.ReadRows("Sheet1") {
	fmt.Printf("row %d spans columns %d to %d\n", row.Index, row.FirstCol, row.LastCol)
}
```

### Password-protected workbooks

A workbook saved with a password to open is encrypted. Give its password
with `xls.WithPassword`, which is ignored for a workbook that is not
encrypted:

```go
f, err := xls.OpenFile("report.xls", xls.WithPassword("secret"))
switch {
case errors.Is(err, xls.ErrPasswordRequired):
	// The workbook is encrypted and no password was given.
case errors.Is(err, xls.ErrIncorrectPassword):
	// The password does not open the workbook.
case err != nil:
	log.Fatal(err)
}
```

The RC4 encryption of Excel 97 ("Office 97/2000 compatible") and the RC4
CryptoAPI encryption of later versions are supported. A workbook that Excel
encrypted without a password to open, with its default password
`VelvetSweatshop`, opens without one. XOR obfuscation, a weak encryption of
older versions, is not supported: opening such a workbook returns
`xls.ErrUnsupportedEncryption`. A password that only protects sheets from
changes does not encrypt the workbook, and is not needed to read it.

### Cell types

Each `Cell.Type` reports the Go type stored in `Cell.Value`:

| `CellType`     | `Value` type | Example           |
| -------------- | ------------ | ----------------- |
| `TypeString`   | `string`     | `"hello"`         |
| `TypeNumeric`  | `float64`    | `3.14`            |
| `TypeBoolean`  | `bool`       | `true`            |
| `TypeDate`     | `time.Time`  | `2024-01-01`      |
| `TypeError`    | `string`     | `"#DIV/0!"`       |
| `TypeBlank`    | `nil`        |                   |

Formula cells are returned with the result saved in the workbook; formulas are
not recalculated, and their expressions are not exposed. The saved result uses
the same cell types as other values: numeric results are `TypeNumeric` (or
`TypeDate` when the cell has a date format), and string, boolean, blank, and
error results use their corresponding types. Formula results cannot otherwise
be distinguished from literal cell values.

A cell holding a formula error (`#DIV/0!`, `#N/A`, `#REF!`, etc.) is reported
as `TypeError` rather than being silently dropped or folded into `TypeString`,
so callers can distinguish an error value from literal text that happens to
look like one:

```go
for _, cell := range row.Cells {
	if cell.Type == xls.TypeError {
		log.Printf("%s%d has a formula error: %s", cell.Column, row.Index+1, cell.Value)
		continue
	}
	// ...
}
```

### Formatted values

`Cell.Value` holds the value stored in the workbook. Excel displays it through
the cell's number format: the number `123` with the format `00000` is shown as
`00123`, and `0.125` with the format `0.0%` as `12.5%`. `File.FormattedValue`
returns that displayed text:

```go
for row := range f.ReadRows("Sheet1") {
	for _, cell := range row.Cells {
		fmt.Println(cell.Value, f.FormattedValue(cell)) // 123 00123
	}
}
```

| Stored value | Number format                            | `FormattedValue`        |
| ------------ | ---------------------------------------- | ----------------------- |
| `123`        | `00000`                                  | `00123`                 |
| `0.125`      | `0.0%`                                   | `12.5%`                 |
| `-1234.5`    | `#,##0.00 [$€-40C];(#,##0.00 [$€-40C])`  | `(1,234.50 €)`          |
| `1234567`    | `#,##0,"K"`                              | `1,235K`                |
| `12345`      | `##0.0E+0`                               | `12.3E+3`               |
| `3.14159`    | `# ???/???`                              | `3  16/113`             |
| `2500`       | `[>=1000000]0.0,,"M";[>=1000]0.0,"K";0`  | `2.5K`                  |
| 2024-01-01   | `dddd d mmmm yyyy`                       | `Monday 1 January 2024` |
| 1.5 days     | `[h]:mm`                                 | `36:00`                 |
| 2024-01-15   | `[$-411]ggge"年"m"月"d"日"`               | `令和6年1月15日`          |
| 2024-01-15   | `[$-804]aaaa`                            | `星期一`                 |
| 2024-01-15   | `[$-40C]d mmmm yyyy`                     | `15 janvier 2024`       |
| 2024-01-15   | `bbbb/mm/dd`                             | `2567/01/15`            |
| `"hi"`       | `0.00;@" kg"`                            | `hi kg`                 |

Numbers are rendered for an English (United States) locale, whatever the
language of the Excel that wrote the workbook: `.` is the decimal point and
`,` the thousands separator. As in Excel, numbers are rounded half away from
zero after being rounded to 15 significant digits, so `1.005` with the format
`0.00` is `1.01`. The General format shows up to 15 significant digits, where
Excel shows as many as the column is wide.

Dates follow the language the format asks for, such as `[$-40C]` for French,
or else, as in Excel, the regional settings of the system that saved the
workbook, whose country its COUNTRY record gives (the United States without
one):

- the names of months and days: `[$-40C]dddd d mmmm` is `lundi 15 janvier`,
  and `d-mmm-yy` is `15-janv.-24` in a French workbook and `15-Mrz-24` in a
  German one;
- the built-in dates and times 14 to 22: the short date (format 14) is
  `1/15/2024` in the United States, `15/01/2024` in France, `15.01.2024` in
  Germany and `2024/1/15` in China, and format 21 is `9:05:00` in the United
  States but `09:05:00` in France;
- the long date and time of the system, which `[$-F800]` and `[$-F400]`
  stand for whatever code follows them: `lundi 15 janvier 2024` and
  `13:00:00` in France, `Monday, January 15, 2024` and `1:00:00 PM` in the
  United States. `[$-FC19]` is the long date of Russian, whose months are
  declined after a day: `15 января 2024 г.`.

The names and the long dates and times are those Windows gives 145
languages. A language missing from them takes the names of another country
of the same language, such as Spanish (Spain) for Spanish (United States).
The long date of Thai counts the years of the Buddhist calendar,
`15 มกราคม 2567`; the long dates of calendars whose months are not the
Gregorian ones, such as the Hijri calendar of Saudi Arabia, keep the code
Excel wrote after `[$-F800]`.

The built-in formats 14 to 22 are known for the 48 countries MS-XLS lists,
and can differ from the codes ECMA-376 gives, such as `mm-dd-yy` for format
14. The Chinese, Japanese and Korean versions of Excel show `mmm` and `ddd`
in English.

Chinese, Japanese and Korean dates have codes of their own: `上午/下午`, the day
of the week `aaa` and `aaaa`, and the eras of the Japanese and Taiwanese
calendars (`g` and `e`) are rendered in the language the format asks for,
such as `[$-411]`, or else in the language of the Excel that wrote the
workbook, which its COUNTRY record gives. The built-in date formats that Asian
versions of Excel number 27 to 36 and 50 to 58, which a workbook uses without
writing them, are taken from that language too. The Buddhist year of `bb` and
`bbbb` is 543 years ahead of the Gregorian one.

With several placeholders for the integer part of the mantissa, scientific
notation uses an exponent that is a multiple of their count (engineering
notation): `##0.0E+0` shows `12345` as `12.3E+3`. Fractions are found as
Excel finds them, from the continued fraction of the number, with as many
digits in the denominator as the format allows, or the denominator the format
writes, such as `# ?/8`. With conditions, a number takes the first section
whose condition it meets; with a single section, the numbers that do not
meet its condition are shown as General.

Text is shown through the text section of the format, if it has one: the
fourth section, or the last one when it holds an `@`. Error values are
returned unchanged, booleans as `TRUE` or `FALSE`, and blank cells as an
empty string.

## Reader benchmarks

[benchmarks/](benchmarks) compares reading a large `.xls` file with this
package and four other Go `.xls` readers, with results and instructions for
running it yourself in [benchmarks/README.md](benchmarks/README.md).

## Release workflow for contributors

Merging a pull request into `main` automatically creates a Git tag and a
GitHub release. Before merging, use at most one of these labels to select the
semantic version increment:

- `patch`: bug fixes and other backward-compatible changes (`v1.2.3` to
	`v1.2.4`).
- `minor`: new backward-compatible functionality (`v1.2.3` to `v1.3.0`).
- `major`: breaking API changes (`v1.2.3` to `v2.0.0`).

When no release label is present, the workflow uses `patch`. Do not combine
`patch`, `minor`, and `major` labels on one pull request; the release workflow
will fail if more than one is present.

Use the `skip-release` label for documentation, CI, or other changes that do
not need a new module version. When a pull request with this label is merged,
the publish workflow skips the release entirely.