package xls

import (
	"errors"
	"io"
	"iter"
)

// ReadRows streams the rows of the sheet named sheetName in order. Rows
// are produced synchronously as the returned sequence is iterated.
func (f *File) ReadRows(sheetName string) iter.Seq[Row] {
	return func(yield func(Row) bool) {
		sheet, ok := f.sheetByName(sheetName)
		if !ok {
			return
		}
		f.readSheetRows(sheet, yield)
	}
}

func (f *File) sheetByName(name string) (Sheet, bool) {
	for _, sheet := range f.sheets {
		if sheet.name == name {
			return sheet, true
		}
	}
	return Sheet{}, false
}

func (f *File) numericCell(col int, ixfe uint16, value float64) Cell {
	if f.isDateXFE(ixfe) {
		return addCellDate(col, ixfe, f.excelDateTime(value))
	}
	return addCellNumeric(col, ixfe, value)
}

func (f *File) readSheetRows(sheet Sheet, yield func(Row) bool) {
	stream := f.stream
	if _, err := stream.Seek(int64(sheet.offset), io.SeekStart); err != nil {
		yield(Row{Error: err})
		return
	}

	rr := f.newRecordReader(int64(sheet.offset))

	cur := Row{Index: -1}

	// ROW records for a block of rows arrive together, ahead of the cell
	// records for that block, so a span may need to wait until its row
	// is actually started by a cell.
	pendingSpans := make(map[int][2]uint16)

	type pendingFormulaString struct {
		row  int
		col  int
		ixfe uint16
	}
	var formulaString *pendingFormulaString

	rowWidth := 0
	stopped := false
	flush := func() {
		if cur.Index >= 0 {
			if len(cur.Cells) > rowWidth {
				rowWidth = len(cur.Cells)
			}
			if !stopped && !yield(cur) {
				stopped = true
			}
		}
		cur = Row{Index: -1}
	}

	fail := func(err error) {
		flush()
		if !stopped && !yield(Row{Error: err}) {
			stopped = true
		}
	}

	ensureRow := func(rw int) {
		if cur.Index != rw {
			flush()
			cur.Index = rw
			if rowWidth > 0 {
				cur.Cells = make([]Cell, 0, rowWidth)
			}

			if span, ok := pendingSpans[rw]; ok {
				cur.FirstCol, cur.LastCol = span[0], span[1]
				delete(pendingSpans, rw)
			}
		}
	}

	add := func(rw int, c Cell) {
		ensureRow(rw)
		cur.Cells = append(cur.Cells, c)
	}

	for {
		if stopped {
			return
		}

		rec, err := rr.next()
		if err != nil {
			if !errors.Is(err, io.EOF) {
				fail(err)
			} else {
				flush()
			}
			return
		}

		if rec.recType != recSTRING {
			formulaString = nil
		}

		switch rec.recType {
		case recEOF:
			flush()
			return

		case recRK:
			rw, col, ixfe, value, err := rec.parseRK()
			if err != nil {
				fail(err)
				continue
			}

			add(rw, f.numericCell(col, ixfe, value))
		case recBLANK:
			rw, col, err := rec.parseBLANK()
			if err != nil {
				fail(err)
				continue
			}

			add(rw, addCellBlank(col))
		case recMULBLANK:
			rw, cols, err := rec.parseMULBLANK()
			if err != nil {
				fail(err)
				continue
			}

			for _, col := range cols {
				add(rw, addCellBlank(col))
			}
		case recMULRK:
			rw, cols, ixfes, values, err := rec.parseMULRK()
			if err != nil {
				fail(err)
				continue
			}

			for i := range cols {
				add(rw, f.numericCell(cols[i], ixfes[i], values[i]))
			}
		case recNUMBER:
			rw, col, ixfe, value, err := rec.parseNUMBER()
			if err != nil {
				fail(err)
				continue
			}

			add(rw, f.numericCell(col, ixfe, value))
		case recLABELSST:
			rw, col, ixfe, value, err := rec.parseLABELSST(f.sst)
			if err != nil {
				fail(err)
				continue
			}

			add(rw, addCellString(col, ixfe, value))
		case recLABEL:
			rw, col, ixfe, value, err := rec.parseLABEL()
			if err != nil {
				fail(err)
				continue
			}

			add(rw, addCellString(col, ixfe, value))
		case recRSTRING:
			rw, col, ixfe, value, err := rec.parseRSTRING()
			if err != nil {
				fail(err)
				continue
			}

			add(rw, addCellString(col, ixfe, value))
		case recBOOLERR:
			rw, col, value, isBoolean, err := rec.parseBOOLERR()
			if err != nil {
				fail(err)
				continue
			}

			if isBoolean {
				add(rw, addCellBoolean(col, value.(bool)))
			} else {
				add(rw, addCellError(col, value.(string)))
			}
		case recFORMULA:
			rw, col, ixfe, value, kind, err := rec.parseFORMULA()
			if err != nil {
				fail(err)
				continue
			}

			switch kind {
			case formulaStringPending:
				formulaString = &pendingFormulaString{row: rw, col: col, ixfe: ixfe}
				continue
			case formulaNumeric:
				add(rw, f.numericCell(col, ixfe, value.(float64)))
			case formulaBoolean:
				add(rw, addCellBoolean(col, value.(bool)))
			case formulaErrorValue:
				add(rw, addCellError(col, value.(string)))
			case formulaBlank:
				add(rw, addCellBlank(col))
			}
		case recSTRING:
			if formulaString != nil {
				rw, col, ixfe := formulaString.row, formulaString.col, formulaString.ixfe

				value, err := rec.parseSTRING(rr)
				if err != nil {
					fail(err)
					formulaString = nil
					continue
				}

				add(rw, addCellString(col, ixfe, value))
				formulaString = nil
			}
		case recROW:
			rw, firstCol, lastCol, err := rec.parseROW()
			if err != nil {
				fail(err)
				continue
			}

			if cur.Index == rw {
				cur.FirstCol, cur.LastCol = firstCol, lastCol
			} else {
				pendingSpans[rw] = [2]uint16{firstCol, lastCol}
			}
		default:
			continue
		}

	}
}
