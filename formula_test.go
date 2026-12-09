package xls_test

import (
	"testing"

	"github.com/b0r1ssh/go-xls"
)

func TestXLSReadFormulaResults(t *testing.T) {
	t.Parallel()

	want := []xls.Cell{
		{Column: "A", Type: xls.TypeNumeric, Value: float64(3), Index: 0},
		{Column: "A", Type: xls.TypeBoolean, Value: true, Index: 0},
		{Column: "A", Type: xls.TypeError, Value: "#DIV/0!", Index: 0},
		{Column: "A", Type: xls.TypeString, Value: "text", Index: 0},
		{Column: "A", Type: xls.TypeNumeric, Value: float64(4), Index: 0},
	}

	rows := readRows(openFile(t, "formula.xls"), "Sheet 1")
	if len(rows) != len(want) {
		t.Fatalf("read %d rows, want %d", len(rows), len(want))
	}

	for i, row := range rows {
		if row.Error != nil {
			t.Fatalf("row %d error: %v", row.Index, row.Error)
		}

		if row.Index != i {
			t.Fatalf("row index = %d, want %d", row.Index, i)
		}

		var result xls.Cell
		for _, cell := range row.Cells {
			if cell.Index == 0 {
				result = cell
				break
			}
		}

		if !sameCell(result, want[i]) {
			t.Errorf("row %d result = %#v, want %#v", row.Index, result, want[i])
		}
	}
}
