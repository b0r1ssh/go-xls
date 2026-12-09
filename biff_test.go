package xls_test

import (
	"bytes"
	"io"
	"math"
	"testing"
	"time"

	"github.com/b0r1ssh/cfb"

	"github.com/b0r1ssh/go-xls"
)

func TestXLSOpenReaderErrors(t *testing.T) {
	t.Parallel()

	valid := compoundFile(t, "Workbook", workbookStream(nil, nil))

	t.Run("seekable reader without Size", func(t *testing.T) {
		t.Parallel()

		f, err := xls.OpenReader(failingSeeker{data: valid, failWhence: -1})
		if err != nil {
			t.Fatalf("failed to open reader: %v", err)
		}

		if names := f.SheetNames(); len(names) != 1 || names[0] != testSheet {
			t.Fatalf("SheetNames() = %q, want [%q]", names, testSheet)
		}
	})

	t.Run("empty Workbook stream", func(t *testing.T) {
		t.Parallel()

		f, err := xls.OpenReader(bytes.NewReader(compoundFile(t, "Workbook", nil)))
		if err != nil {
			t.Fatalf("failed to open reader: %v", err)
		}

		if names := f.SheetNames(); len(names) != 0 {
			t.Fatalf("SheetNames() = %q, want none", names)
		}
	})

	workbookStorage := func(t *testing.T) []byte {
		t.Helper()

		root := cfb.NewRoot()
		if _, err := root.AddStorage("Workbook"); err != nil {
			t.Fatalf("failed to add storage: %v", err)
		}

		var buf bytes.Buffer
		if _, err := root.WriteTo(&buf); err != nil {
			t.Fatalf("failed to write compound file: %v", err)
		}
		return buf.Bytes()
	}

	tests := []struct {
		name string
		r    func(t *testing.T) io.ReaderAt
	}{
		{"reader without Size or Seek", func(*testing.T) io.ReaderAt {
			return readerAtOnly{bytes.NewReader(valid)}
		}},
		{"seek to end fails", func(*testing.T) io.ReaderAt {
			return failingSeeker{data: valid, failWhence: io.SeekEnd}
		}},
		{"seek back to start fails", func(*testing.T) io.ReaderAt {
			return failingSeeker{data: valid, failWhence: io.SeekStart}
		}},
		{"no Workbook stream", func(t *testing.T) io.ReaderAt {
			return bytes.NewReader(compoundFile(t, "Book", workbookStream(nil, nil)))
		}},
		{"Workbook is a storage", func(t *testing.T) io.ReaderAt {
			return bytes.NewReader(workbookStorage(t))
		}},
		{"truncated record header", func(t *testing.T) io.ReaderAt {
			return bytes.NewReader(compoundFile(t, "Workbook", []byte{0x85, 0x00}))
		}},
		{"malformed FORMAT", func(t *testing.T) io.ReaderAt {
			return bytes.NewReader(compoundFile(t, "Workbook", workbookStream([][]byte{
				record(recFORMAT, u16(164)),
			}, nil)))
		}},
		{"truncated FORMAT string", func(t *testing.T) io.ReaderAt {
			return bytes.NewReader(compoundFile(t, "Workbook", workbookStream([][]byte{
				record(recFORMAT, u16(164), u16(10), []byte{0}, []byte("yy")),
			}, nil)))
		}},
		{"malformed XF", func(t *testing.T) io.ReaderAt {
			return bytes.NewReader(compoundFile(t, "Workbook", workbookStream([][]byte{
				record(recXF, u16(0)),
			}, nil)))
		}},
		{"malformed DATEMODE", func(t *testing.T) io.ReaderAt {
			return bytes.NewReader(compoundFile(t, "Workbook", workbookStream([][]byte{
				record(recDATEMODE, []byte{1}),
			}, nil)))
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if _, err := xls.OpenReader(tt.r(t)); err == nil {
				t.Fatalf("expected an error")
			}
		})
	}
}

func TestXLSReadRowsMalformedRecords(t *testing.T) {
	t.Parallel()

	pendingString := record(recFORMULA, cell(0, 0, 0), formulaResult(0, 0))

	tests := []struct {
		name  string
		sheet [][]byte
	}{
		{"truncated record body", [][]byte{{0x03, 0x02, 0x0A, 0x00, 0x01, 0x02}}},
		{"short RK", [][]byte{record(recRK, cell(0, 0, 0))}},
		{"short NUMBER", [][]byte{record(recNUMBER, cell(0, 0, 0))}},
		{"short BLANK", [][]byte{record(recBLANK, u16(0))}},
		{"short MULBLANK", [][]byte{record(recMULBLANK, u16(0), u16(0))}},
		{"short MULRK", [][]byte{record(recMULRK, u16(0), u16(0))}},
		{"short LABELSST", [][]byte{record(recLABELSST, cell(0, 0, 0))}},
		{"short LABEL", [][]byte{record(recLABEL, cell(0, 0, 0))}},
		{"short RSTRING", [][]byte{record(recRSTRING, cell(0, 0, 0))}},
		{"short BOOLERR", [][]byte{record(recBOOLERR, cell(0, 0, 0))}},
		{"short FORMULA", [][]byte{record(recFORMULA, cell(0, 0, 0))}},
		{"short ROW", [][]byte{record(recROW, u16(0), u16(0))}},

		{"LABEL truncated string header", [][]byte{record(recLABEL, cell(0, 0, 0), u16(1))}},
		{"LABEL invalid string flags", [][]byte{record(recLABEL, cell(0, 0, 0), u16(1), []byte{0x02}, []byte("a"))}},
		{"LABEL truncated rich header", [][]byte{record(recLABEL, cell(0, 0, 0), u16(1), []byte{0x08, 0})}},
		{"LABEL truncated ext header", [][]byte{record(recLABEL, cell(0, 0, 0), u16(1), []byte{0x04, 0, 0})}},
		{"LABEL truncated ext data", [][]byte{record(recLABEL, cell(0, 0, 0), u16(1), []byte{0x04}, u32(100))}},
		{"LABEL truncated chars", [][]byte{record(recLABEL, cell(0, 0, 0), u16(5), []byte{0}, []byte("ab"))}},
		{"LABEL truncated rich runs", [][]byte{record(recLABEL, cell(0, 0, 0), u16(1), []byte{0x08}, u16(1), []byte("a"))}},
		{"RSTRING invalid string", [][]byte{record(recRSTRING, cell(0, 0, 0), u16(1), []byte{0x02}, []byte("a"))}},

		{"FORMULA unknown result type", [][]byte{record(recFORMULA, cell(0, 0, 0), formulaResult(9, 0))}},

		{"STRING truncated header", [][]byte{pendingString, record(recSTRING, []byte{1})}},
		{"STRING header followed by non-CONTINUE", [][]byte{pendingString, record(recSTRING, []byte{1}), record(recEOF)}},
		{"STRING truncated rich header", [][]byte{pendingString, record(recSTRING, u16(1), []byte{0x08})}},
		{"STRING truncated ext header", [][]byte{pendingString, record(recSTRING, u16(1), []byte{0x04})}},
		{"STRING truncated chars", [][]byte{pendingString, record(recSTRING, u16(5), []byte{0}, []byte("ab"))}},
		{"STRING truncated high-byte char", [][]byte{pendingString, record(recSTRING, u16(1), []byte{0x01, 'a'})}},
		{"STRING truncated trailer", [][]byte{pendingString, record(recSTRING, u16(1), []byte{0x08}, u16(1), []byte("a"))}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			f := buildWorkbook(t, nil, tt.sheet)
			if err := firstError(f, testSheet); err == nil {
				t.Fatalf("expected a row error")
			}
		})
	}
}

func TestXLSReadRowsAfterError(t *testing.T) {
	t.Parallel()

	sheet := [][]byte{
		record(recNUMBER, cell(0, 0, 0)),
		record(recNUMBER, cell(1, 0, 0), f64(2)),
	}

	t.Run("keeps reading after a malformed record", func(t *testing.T) {
		t.Parallel()

		rows := readRows(buildWorkbook(t, nil, sheet), testSheet)
		if len(rows) != 2 {
			t.Fatalf("got %d rows, want 2", len(rows))
		}

		if rows[0].Error == nil {
			t.Fatalf("row 0: expected an error")
		}

		if rows[1].Index != 1 {
			t.Fatalf("row 1 index = %d, want 1", rows[1].Index)
		}

		assertCells(t, rows[1].Cells, []xls.Cell{
			{Column: "A", Type: xls.TypeNumeric, Value: float64(2), Index: 0},
		})
	})

	t.Run("break on error row", func(t *testing.T) {
		t.Parallel()

		f := buildWorkbook(t, nil, sheet)
		for row := range f.ReadRows(testSheet) {
			if row.Error != nil {
				break
			}
		}
	})
}

func TestXLSReadRowsEarlyBreak(t *testing.T) {
	t.Parallel()

	f := buildWorkbook(t, nil, [][]byte{
		record(recNUMBER, cell(0, 0, 0), f64(1)),
		record(recNUMBER, cell(1, 0, 0), f64(2)),
		record(recNUMBER, cell(2, 0, 0), f64(3)),
	})

	n := 0
	for range f.ReadRows(testSheet) {
		n++
		break
	}

	if n != 1 {
		t.Fatalf("got %d rows, want 1", n)
	}
}

func TestXLSReadRowsRowSpan(t *testing.T) {
	t.Parallel()

	f := buildWorkbook(t, nil, [][]byte{
		record(recNUMBER, cell(0, 1, 0), f64(1)),
		record(recROW, u16(0), u16(1), u16(3)),
	})

	rows := readRows(f, testSheet)
	if len(rows) != 1 {
		t.Fatalf("got %d rows, want 1", len(rows))
	}

	if rows[0].FirstCol != 1 || rows[0].LastCol != 2 {
		t.Fatalf("span = [%d, %d], want [1, 2]", rows[0].FirstCol, rows[0].LastCol)
	}
}

// rkFloat RK-encodes v as a truncated IEEE 754 double. v must have zeros
// in its 34 low-order mantissa bits.
func rkFloat(v float64) uint32 {
	return uint32(math.Float64bits(v)>>32) &^ 0x3
}

func TestXLSReadRowsCellValues(t *testing.T) {
	t.Parallel()

	// XF 0 is a plain number, XF 1 a date.
	dateXF := [][]byte{xf(0), xf(14)}
	pendingString := record(recFORMULA, cell(0, 0, 0), formulaResult(0, 0))
	str := func(col int, s string) xls.Cell {
		return xls.Cell{Column: string(rune('A' + col)), Type: xls.TypeString, Value: s, Index: col}
	}
	num := func(col int, v float64) xls.Cell {
		return xls.Cell{Column: string(rune('A' + col)), Type: xls.TypeNumeric, Value: v, Index: col}
	}
	date := func(col int, v time.Time) xls.Cell {
		return xls.Cell{Column: string(rune('A' + col)), Type: xls.TypeDate, Value: v, Index: col}
	}
	day1 := time.Date(1900, time.January, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name    string
		globals [][]byte
		sheet   [][]byte
		want    []xls.Cell
	}{
		{
			name:  "RK float",
			sheet: [][]byte{record(recRK, cell(0, 0, 0), u32(rkFloat(1.5)))},
			want:  []xls.Cell{num(0, 1.5)},
		},
		{
			name:  "RK float divided by 100",
			sheet: [][]byte{record(recRK, cell(0, 0, 0), u32(rkFloat(150)|0x1))},
			want:  []xls.Cell{num(0, 1.5)},
		},
		{
			name:    "RK date",
			globals: dateXF,
			sheet:   [][]byte{record(recRK, cell(0, 0, 1), u32(1<<2|0x2))},
			want:    []xls.Cell{date(0, day1)},
		},
		{
			name:    "MULRK mixed number and date",
			globals: dateXF,
			sheet: [][]byte{record(recMULRK, u16(0), u16(0),
				u16(0), u32(1<<2|0x2),
				u16(1), u32(1<<2|0x2),
				u16(1))},
			want: []xls.Cell{num(0, 1), date(1, day1)},
		},
		{
			name:    "NUMBER after Excel's 1900 leap day",
			globals: dateXF,
			sheet:   [][]byte{record(recNUMBER, cell(0, 0, 1), f64(61))},
			want:    []xls.Cell{date(0, time.Date(1900, time.March, 1, 0, 0, 0, 0, time.UTC))},
		},
		{
			name:    "NUMBER in the 1904 date system",
			globals: append([][]byte{record(recDATEMODE, u16(1))}, dateXF...),
			sheet:   [][]byte{record(recNUMBER, cell(0, 0, 1), f64(1.5))},
			want:    []xls.Cell{date(0, time.Date(1904, time.January, 2, 12, 0, 0, 0, time.UTC))},
		},
		{
			name:  "NUMBER with an unknown XF index",
			sheet: [][]byte{record(recNUMBER, cell(0, 0, 7), f64(1))},
			want:  []xls.Cell{num(0, 1)},
		},
		{
			name:  "column past the precomputed labels",
			sheet: [][]byte{record(recNUMBER, cell(0, 300, 0), f64(1))},
			want:  []xls.Cell{{Column: "KO", Type: xls.TypeNumeric, Value: float64(1), Index: 300}},
		},
		{
			name:    "FORMULA date",
			globals: dateXF,
			sheet:   [][]byte{record(recFORMULA, cell(0, 0, 1), f64(1))},
			want:    []xls.Cell{date(0, day1)},
		},
		{
			name:  "FORMULA blank",
			sheet: [][]byte{record(recFORMULA, cell(0, 0, 0), formulaResult(3, 0))},
			want:  []xls.Cell{{Column: "A", Type: xls.TypeBlank, Index: 0}},
		},
		{
			name:  "FORMULA false",
			sheet: [][]byte{record(recFORMULA, cell(0, 0, 0), formulaResult(1, 0))},
			want:  []xls.Cell{{Column: "A", Type: xls.TypeBoolean, Value: false, Index: 0}},
		},
		{
			name:  "FORMULA #N/A",
			sheet: [][]byte{record(recFORMULA, cell(0, 0, 0), formulaResult(2, 0x2A))},
			want:  []xls.Cell{{Column: "A", Type: xls.TypeError, Value: "#N/A", Index: 0}},
		},
		{
			name: "SST string with extended data",
			globals: [][]byte{record(recSST, u32(1), u32(1),
				u16(2), []byte{0x04}, u32(2), []byte("hi"), []byte{0, 0})},
			sheet: [][]byte{record(recLABELSST, cell(0, 0, 0), u32(0))},
			want:  []xls.Cell{str(0, "hi")},
		},
		{
			name: "SST rich string with extended data",
			globals: [][]byte{record(recSST, u32(1), u32(1),
				u16(2), []byte{0x0C}, u16(1), u32(2), []byte("hi"), make([]byte, 4), []byte{0, 0})},
			sheet: [][]byte{record(recLABELSST, cell(0, 0, 0), u32(0))},
			want:  []xls.Cell{str(0, "hi")},
		},
		{
			name:  "LABELSST index out of range",
			sheet: [][]byte{record(recLABELSST, cell(0, 0, 0), u32(5))},
			want:  []xls.Cell{str(0, "")},
		},
		{
			name:  "LABEL with UTF-16 characters",
			sheet: [][]byte{record(recLABEL, cell(0, 0, 0), u16(2), []byte{0x01}, u16(0x00E9), u16(0x20AC))},
			want:  []xls.Cell{str(0, "é€")},
		},
		{
			name: "LABEL rich string with extended data",
			sheet: [][]byte{record(recLABEL, cell(0, 0, 0),
				u16(1), []byte{0x0C}, u16(1), u32(2), []byte("a"), make([]byte, 4), []byte{0, 0})},
			want: []xls.Cell{str(0, "a")},
		},
		{
			name: "STRING rich string with extended data",
			sheet: [][]byte{pendingString, record(recSTRING,
				u16(2), []byte{0x0C}, u16(1), u32(2), []byte("ab"), make([]byte, 4), []byte{0, 0})},
			want: []xls.Cell{str(0, "ab")},
		},
		{
			name:  "STRING with UTF-16 characters",
			sheet: [][]byte{pendingString, record(recSTRING, u16(1), []byte{0x01}, u16(0x20AC))},
			want:  []xls.Cell{str(0, "€")},
		},
		{
			name: "STRING characters continued with a different width",
			sheet: [][]byte{
				pendingString,
				record(recSTRING, u16(4), []byte{0x00}, []byte("ab")),
				record(recCONTINUE, []byte{0x01}, u16('c'), u16('d')),
			},
			want: []xls.Cell{str(0, "abcd")},
		},
		{
			name: "STRING trailer split across CONTINUE",
			sheet: [][]byte{
				pendingString,
				record(recSTRING, u16(1), []byte{0x08}, u16(1), []byte("a"), []byte{0, 0}),
				record(recCONTINUE, []byte{0, 0}),
			},
			want: []xls.Cell{str(0, "a")},
		},
		{
			name:  "STRING without a pending formula",
			sheet: [][]byte{record(recSTRING, u16(1), []byte{0}, []byte("a"))},
			want:  nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assertCells(t, readCells(t, buildWorkbook(t, tt.globals, tt.sheet), testSheet), tt.want)
		})
	}
}

func TestXLSDateFormats(t *testing.T) {
	t.Parallel()

	format := func(ifmt uint16, code string) []byte {
		return record(recFORMAT, u16(ifmt), u16(uint16(len(code))), []byte{0}, []byte(code))
	}

	tests := []struct {
		name    string
		formats [][]byte
		ifmt    uint16
		want    xls.CellType
	}{
		{"builtin General", nil, 0, xls.TypeNumeric},
		{"builtin short date", nil, 14, xls.TypeDate},
		{"builtin short date and time", nil, 22, xls.TypeDate},
		{"builtin CJK date first", nil, 27, xls.TypeDate},
		{"builtin CJK date last", nil, 36, xls.TypeDate},
		{"builtin accounting", nil, 37, xls.TypeNumeric},
		{"builtin mm:ss", nil, 45, xls.TypeDate},
		{"builtin mm:ss.0", nil, 47, xls.TypeDate},
		{"builtin text", nil, 49, xls.TypeNumeric},
		{"custom date", [][]byte{format(164, "yyyy-mm-dd")}, 164, xls.TypeDate},
		{"custom date in UTF-16", [][]byte{record(recFORMAT, u16(164), u16(2), []byte{0x01}, u16('d'), u16('d'))}, 164, xls.TypeDate},
		{"custom General", [][]byte{format(164, "General")}, 164, xls.TypeNumeric},
		{"custom quoted literal", [][]byte{format(164, `0.00"days"`)}, 164, xls.TypeNumeric},
		{"custom escaped character", [][]byte{format(164, `0\d`)}, 164, xls.TypeNumeric},
		{"custom color", [][]byte{format(164, "[Red]0.00")}, 164, xls.TypeNumeric},
		{"custom date only in second section", [][]byte{format(164, "0;yyyy")}, 164, xls.TypeNumeric},
		{"custom code overrides builtin", [][]byte{format(14, "0.00")}, 14, xls.TypeNumeric},
		{"custom Japanese era", [][]byte{format(164, "[$-411]ge")}, 164, xls.TypeDate},
		{"custom exponent", [][]byte{format(164, "0.0E+0")}, 164, xls.TypeNumeric},
		{"custom Buddhist year", [][]byte{format(164, "bbbb")}, 164, xls.TypeDate},
		{"custom Buddhist year with text", [][]byte{format(164, `"Year "bb`)}, 164, xls.TypeDate},
		{"custom escaped b", [][]byte{format(164, `0\b`)}, 164, xls.TypeNumeric},
		{"custom quoted b", [][]byte{format(164, `0"b"`)}, 164, xls.TypeNumeric},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			globals := append(tt.formats, xf(0), xf(tt.ifmt))
			cells := readCells(t, buildWorkbook(t, globals, [][]byte{
				record(recNUMBER, cell(0, 0, 1), f64(1)),
			}), testSheet)

			if len(cells) != 1 {
				t.Fatalf("got %d cells, want 1", len(cells))
			}

			if cells[0].Type != tt.want {
				t.Fatalf("type = %d, want %d", cells[0].Type, tt.want)
			}
		})
	}
}

func TestXLSFormulaErrorCodes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		code byte
		want string
	}{
		{0x00, "#NULL!"},
		{0x07, "#DIV/0!"},
		{0x0F, "#VALUE!"},
		{0x17, "#REF!"},
		{0x1D, "#NAME?"},
		{0x24, "#NUM!"},
		{0x2A, "#N/A"},
		{0x2B, "#GETTING_DATA"},
		{0x99, "#ERROR(0x99)!"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			t.Parallel()

			cells := readCells(t, buildWorkbook(t, nil, [][]byte{
				record(recBOOLERR, cell(0, 0, 0), []byte{tt.code, 1}),
			}), testSheet)

			assertCells(t, cells, []xls.Cell{
				{Column: "A", Type: xls.TypeError, Value: tt.want, Index: 0},
			})
		})
	}
}
