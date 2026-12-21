package xls_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"math"
	"testing"

	"github.com/b0r1ssh/cfb"

	"github.com/b0r1ssh/go-xls"
)

// BIFF8 record types used to build workbooks in tests.
// https://learn.microsoft.com/en-us/openspecs/office_file_formats/ms-xls/43684742-8fcd-4fcd-92df-157d8d7241f9
const (
	recFORMULA    = 0x0006
	recEOF        = 0x000A
	recDATEMODE   = 0x0022
	recFILEPASS   = 0x002F
	recCOUNTRY    = 0x008C
	recCONTINUE   = 0x003C
	recBOUNDSHEET = 0x0085
	recMULRK      = 0x00BD
	recMULBLANK   = 0x00BE
	recRSTRING    = 0x00D6
	recXF         = 0x00E0
	recSST        = 0x00FC
	recLABELSST   = 0x00FD
	recBLANK      = 0x0201
	recNUMBER     = 0x0203
	recLABEL      = 0x0204
	recBOOLERR    = 0x0205
	recSTRING     = 0x0207
	recROW        = 0x0208
	recRK         = 0x027E
	recFORMAT     = 0x041E
	recBOF        = 0x0809
)

const testSheet = "Sheet1"

func cat(parts ...[]byte) []byte {
	var out []byte
	for _, p := range parts {
		out = append(out, p...)
	}
	return out
}

func u16(v uint16) []byte { return binary.LittleEndian.AppendUint16(nil, v) }

func u32(v uint32) []byte { return binary.LittleEndian.AppendUint32(nil, v) }

func f64(v float64) []byte { return binary.LittleEndian.AppendUint64(nil, math.Float64bits(v)) }

func record(recType uint16, body ...[]byte) []byte {
	data := cat(body...)
	return cat(u16(recType), u16(uint16(len(data))), data)
}

func cell(row, col, ixfe uint16) []byte {
	return cat(u16(row), u16(col), u16(ixfe))
}

func xf(ifmt uint16) []byte {
	return record(recXF, u16(0), u16(ifmt))
}

func formulaResult(kind, value byte) []byte {
	return []byte{kind, 0, value, 0, 0, 0, 0xFF, 0xFF}
}

func workbookStream(globals, sheet [][]byte) []byte {
	g := cat(globals...)

	name := []byte(testSheet)
	boundsheet := func(offset uint32) []byte {
		return record(recBOUNDSHEET, u32(offset), []byte{0, 0, byte(len(name)), 0}, name)
	}
	eof := record(recEOF)

	offset := len(g) + len(boundsheet(0)) + len(eof)
	return cat(g, boundsheet(uint32(offset)), eof, cat(sheet...))
}

// compoundFile wraps stream in a CFB container as a stream called name.
func compoundFile(t *testing.T, name string, stream []byte) []byte {
	t.Helper()

	root := cfb.NewRoot()
	if err := root.AddStream(name, stream); err != nil {
		t.Fatalf("failed to add stream %q: %v", name, err)
	}

	var buf bytes.Buffer
	if _, err := root.WriteTo(&buf); err != nil {
		t.Fatalf("failed to write compound file: %v", err)
	}
	return buf.Bytes()
}

func buildWorkbook(t *testing.T, globals, sheet [][]byte) *xls.File {
	t.Helper()

	data := compoundFile(t, "Workbook", workbookStream(globals, sheet))
	f, err := xls.OpenReader(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("failed to open built workbook: %v", err)
	}
	return f
}

func openFile(t *testing.T, name string) *xls.File {
	t.Helper()

	f, err := xls.OpenFile("testdata/" + name)
	if err != nil {
		t.Fatalf("failed to open %s: %v", name, err)
	}
	return f
}

func readRows(f *xls.File, sheet string) []xls.Row {
	var rows []xls.Row
	for row := range f.ReadRows(sheet) {
		rows = append(rows, row)
	}
	return rows
}

func readCells(t *testing.T, f *xls.File, sheet string) []xls.Cell {
	t.Helper()

	var cells []xls.Cell
	for _, row := range readRows(f, sheet) {
		if row.Error != nil {
			t.Fatalf("row %d: unexpected error: %v", row.Index, row.Error)
		}
		cells = append(cells, row.Cells...)
	}
	return cells
}

func firstError(f *xls.File, sheet string) error {
	for _, row := range readRows(f, sheet) {
		if row.Error != nil {
			return row.Error
		}
	}
	return nil
}

func assertCells(t *testing.T, got, want []xls.Cell) {
	t.Helper()

	if len(got) != len(want) {
		t.Fatalf("got %d cells %+v, want %d %+v", len(got), got, len(want), want)
	}

	for i := range want {
		if !sameCell(got[i], want[i]) {
			t.Errorf("cell %d = %#v, want %#v", i, got[i], want[i])
		}
	}
}

// sameCell reports whether two cells have the same exported fields. Cells
// read from a workbook also hold the index of their XF record, which tests
// cannot set.
func sameCell(a, b xls.Cell) bool {
	return a.Column == b.Column && a.Index == b.Index && a.Type == b.Type && a.Value == b.Value
}

type readerAtOnly struct{ r io.ReaderAt }

func (r readerAtOnly) ReadAt(p []byte, off int64) (int, error) { return r.r.ReadAt(p, off) }

type failingSeeker struct {
	data       []byte
	failWhence int
}

func (s failingSeeker) ReadAt(p []byte, off int64) (int, error) {
	return bytes.NewReader(s.data).ReadAt(p, off)
}

func (s failingSeeker) Seek(offset int64, whence int) (int64, error) {
	if whence == s.failWhence {
		return 0, errors.New("seek failed")
	}
	if whence == io.SeekEnd {
		return int64(len(s.data)) + offset, nil
	}
	return offset, nil
}
