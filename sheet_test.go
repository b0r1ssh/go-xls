package xls_test

import (
	"testing"
	"time"

	"github.com/b0r1ssh/go-xls"
)

func TestXLSReadRows(t *testing.T) {
	t.Parallel()

	t.Run("valid sheet", func(t *testing.T) {
		t.Parallel()

		f := openFile(t, "valid.xls")
		if rows := readRows(f, "Sheet 1"); len(rows) == 0 {
			t.Fatalf("expected rows for valid sheet, got 0")
		}
	})

	t.Run("invalid sheet", func(t *testing.T) {
		t.Parallel()

		f := openFile(t, "valid.xls")
		if rows := readRows(f, "Sheet 2"); len(rows) != 0 {
			t.Fatalf("expected 0 rows for invalid sheet, got %d", len(rows))
		}
	})

	t.Run("basic cell type", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name          string
			expectedRows  int
			expectedCells []xls.Cell
		}{
			{"number.xls", 1, []xls.Cell{{Column: "A", Type: xls.TypeNumeric, Value: float64(1), Index: 0}}},
			{"string.xls", 1, []xls.Cell{{Column: "A", Type: xls.TypeString, Value: "hello", Index: 0}}},
			{"label.xls", 1, []xls.Cell{{Column: "A", Type: xls.TypeString, Value: "x", Index: 0}}},
			{"rstring.xls", 1, []xls.Cell{{Column: "A", Type: xls.TypeString, Value: "x", Index: 0}}},
			{"multi_number.xls", 1, []xls.Cell{
				{Column: "A", Type: xls.TypeNumeric, Value: float64(1), Index: 0},
				{Column: "B", Type: xls.TypeNumeric, Value: float64(2), Index: 1},
				{Column: "C", Type: xls.TypeNumeric, Value: float64(3), Index: 2},
			}},
			{"bool.xls", 1, []xls.Cell{
				{Column: "A", Type: xls.TypeBoolean, Value: true, Index: 0},
				{Column: "B", Type: xls.TypeError, Value: "#DIV/0!", Index: 1},
			}},
			{"date.xls", 1, []xls.Cell{
				{Column: "A", Type: xls.TypeDate, Value: time.Date(1901, time.January, 1, 0, 0, 0, 0, time.UTC), Index: 0},
				{Column: "B", Type: xls.TypeDate, Value: time.Date(1901, time.January, 1, 0, 0, 0, 0, time.UTC), Index: 1},
				{Column: "C", Type: xls.TypeDate, Value: time.Date(1901, time.January, 1, 0, 0, 0, 0, time.UTC), Index: 2},
			}},
			{"pourcentage.xls", 1, []xls.Cell{{Column: "A", Type: xls.TypeNumeric, Value: float64(0.01), Index: 0}}},
			{"hour.xls", 1, []xls.Cell{{Column: "A", Type: xls.TypeDate, Value: time.Date(1900, time.January, 1, 1, 0, 0, 0, time.UTC), Index: 0}}},
			{"blank.xls", 1, []xls.Cell{
				{Column: "A", Type: xls.TypeBlank, Value: nil, Index: 0},
				{Column: "B", Type: xls.TypeBlank, Value: nil, Index: 1},
				{Column: "C", Type: xls.TypeBlank, Value: nil, Index: 2},
			}},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				f := openFile(t, tt.name)

				rows := readRows(f, "Sheet 1")
				if len(rows) != tt.expectedRows {
					t.Fatalf("expected %d rows for %s, got %d", tt.expectedRows, tt.name, len(rows))
				}

				for i := range tt.expectedRows {
					if rows[i].Index != i {
						t.Fatalf("expected row index %d for %s, got %d", i, tt.name, rows[i].Index)
					}
				}

				assertCells(t, readCells(t, f, "Sheet 1"), tt.expectedCells)
			})
		}
	})

	t.Run("first and last col", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name             string
			expectedFirstCol uint16
			expectedLastCol  uint16
		}{
			{"string.xls", 0, 0},
			{"label.xls", 0, 0},
			{"rstring.xls", 0, 0},
			{"multi_number.xls", 0, 2},
			{"blank.xls", 0, 2},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				rows := readRows(openFile(t, tt.name), "Sheet 1")
				if len(rows) == 0 {
					t.Fatalf("expected rows for %s, got 0", tt.name)
				}

				row := rows[0]
				if row.FirstCol != tt.expectedFirstCol {
					t.Fatalf("expected FirstCol %d for %s, got %d", tt.expectedFirstCol, tt.name, row.FirstCol)
				}
				if row.LastCol != tt.expectedLastCol {
					t.Fatalf("expected LastCol %d for %s, got %d", tt.expectedLastCol, tt.name, row.LastCol)
				}
			})
		}
	})

	t.Run("malformed cell record", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name string
		}{
			{"invalid_number.xls"},
			{"invalid_string.xls"},
			{"invalid_bool.xls"},
			{"invalid_multi_number.xls"},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				if err := firstError(openFile(t, tt.name), "Sheet 1"); err == nil {
					t.Fatalf("expected a row error for %s, got none", tt.name)
				}
			})
		}
	})

	t.Run("unicode sheet name", func(t *testing.T) {
		t.Parallel()

		rows := readRows(openFile(t, "unicode_sheet.xls"), "日本語")
		if len(rows) != 1 {
			t.Fatalf("expected 1 row, got %d", len(rows))
		}

		assertCells(t, rows[0].Cells, []xls.Cell{
			{Column: "A", Type: xls.TypeNumeric, Value: float64(1), Index: 0},
			{Column: "B", Type: xls.TypeString, Value: "日本語", Index: 1},
		})
	})

	t.Run("big sheet", func(t *testing.T) {
		t.Parallel()

		if rows := readRows(openFile(t, "big.xls"), "Sheet 1"); len(rows) != 15000 {
			t.Fatalf("expected 15000 rows for big.xls, got %d", len(rows))
		}
	})
}
