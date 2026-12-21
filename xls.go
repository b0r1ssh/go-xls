// Package xls reads legacy Microsoft Excel .xls (BIFF8) workbooks. It
// exposes the sheet names of a workbook and streams each sheet's rows
// without loading the whole sheet into memory.
package xls

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/b0r1ssh/cfb"
)

type streamReader interface {
	io.Reader
	io.Seeker
}

// Sheet is a worksheet within a workbook.
type Sheet struct {
	// Name is the worksheet's name as shown in Excel.
	name string

	offset uint32
}

// File is an opened .xls workbook. Call Close when done with it.
type File struct {
	stream streamReader

	sheets []Sheet

	// https://learn.microsoft.com/en-us/openspecs/office_file_formats/ms-xls/3f52609d-816f-44a7-aad1-e0fe2abccebd
	sst []string

	// dateSystem1904 indicates whether the workbook uses the 1904 date system
	// (epoch 1904-01-01) instead of the default 1900 system.
	// https://learn.microsoft.com/en-us/openspecs/office_file_formats/ms-xls/4a5e900a-0eb0-4355-8fc1-81aab8f46e8b
	dateSystem1904 bool

	// locale is the language of the Excel that wrote the workbook, if it is
	// an Asian one, as its COUNTRY record tells. It decides the built-in
	// formats 27 to 36 and 50 to 58, and the default language of the Asian
	// date codes.
	// https://learn.microsoft.com/en-us/openspecs/office_file_formats/ms-xls/2f0dac00-7bd3-4c19-a8d2-aef9b5dc8f6c
	locale locale

	// region is how the system that saved the workbook shows dates and
	// times, as its COUNTRY record tells, or else as in the United States.
	// It decides the built-in formats 14 to 22.
	region regionalFormats

	// xfFormats holds the compiled number format of each XF record, by XF
	// index; nil means General. Computed once after parsing since the
	// FORMAT and XF records don't change afterward.
	xfFormats []*numFormat

	// keys decrypt the Workbook stream of an encrypted workbook; nil if
	// it is not encrypted.
	keys blockKeys
}

// Option sets how OpenFile and OpenReader open a workbook.
type Option func(*options)

type options struct {
	password string
}

// WithPassword gives the password that opens a workbook encrypted with a
// password to open. It is ignored for a workbook that is not encrypted.
func WithPassword(password string) Option {
	return func(o *options) {
		o.password = password
	}
}

// OpenFile opens the .xls workbook at path. The returned File must be
// closed with Close.
//
// A workbook encrypted with a password to open needs that password, given
// with WithPassword: without it, OpenFile returns ErrPasswordRequired, and
// with a wrong one, ErrIncorrectPassword. A workbook that Excel encrypted
// without a password to open needs none.
func OpenFile(path string, opts ...Option) (*File, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	// read the whole file up front so the CFB reader serves sectors from
	// memory instead of issuing a syscall per sector.
	return OpenReader(bytes.NewReader(data), opts...)
}

// OpenReader opens a .xls workbook from r. Unlike OpenFile, the caller
// retains ownership of r and Close will not close it. An encrypted
// workbook needs its password, as with OpenFile.
func OpenReader(r io.ReaderAt, opts ...Option) (*File, error) {
	var o options
	for _, opt := range opts {
		opt(&o)
	}

	size, err := readerSize(r)
	if err != nil {
		return nil, err
	}

	container, err := cfb.Open(r, size)
	if err != nil {
		return nil, err
	}

	entry := container.Root.Find("Workbook")
	if entry == nil {
		return nil, errors.New("xls: stream Workbook not found")
	}

	stream, err := entry.Open()
	if err != nil {
		return nil, err
	}

	f := &File{
		stream: stream,
	}

	if err := f.compute(o.password); err != nil {
		return nil, err
	}

	return f, nil
}

func readerSize(r io.ReaderAt) (int64, error) {
	if s, ok := r.(interface{ Size() int64 }); ok {
		return s.Size(), nil
	}

	seeker, ok := r.(io.Seeker)
	if !ok {
		return 0, fmt.Errorf("xls: reader must implement Size() int64 or io.Seeker")
	}

	size, err := seeker.Seek(0, io.SeekEnd)
	if err != nil {
		return 0, err
	}

	if _, err := seeker.Seek(0, io.SeekStart); err != nil {
		return 0, err
	}

	return size, nil
}

// SheetNames returns the names of the workbook's visible worksheets, in
// the order they appear in Excel.
func (f *File) SheetNames() []string {
	names := make([]string, len(f.sheets))
	for i, sheet := range f.sheets {
		names[i] = sheet.name
	}
	return names
}

// newRecordReader returns a reader of the records of the Workbook stream
// from offset, the start of a record, at which the stream is.
func (f *File) newRecordReader(offset int64) *recordReader {
	rr := &recordReader{r: f.stream, pos: offset}
	if f.keys != nil {
		rr.dec = newDecrypter(f.keys)
	}
	return rr
}

func (f *File) compute(password string) error {
	rr := f.newRecordReader(0)

	var (
		sheets []Sheet

		// formats maps a custom number format index (ifmt) to its
		// format code, as defined by FORMAT records.
		// https://learn.microsoft.com/en-us/openspecs/office_file_formats/ms-xls/300280fd-e4fe-4675-a924-4d383af48d3b
		formats map[uint16]string

		// xfFormats holds the number format index (ifmt) of each XF record,
		// in the order the XF records appear in the stream.
		// https://learn.microsoft.com/en-us/openspecs/office_file_formats/ms-xls/993d15c4-ec04-43e9-ba36-594dfb336c6d
		xfFormats []uint16

		// country holds the country codes of the COUNTRY record: the one
		// of the system's regional settings, then the one of Excel's user
		// interface.
		// https://learn.microsoft.com/en-us/openspecs/office_file_formats/ms-xls/440b4cc6-215f-439a-af5b-f1b666c1af78
		country []uint16
	)

loop:
	for {
		rec, err := rr.next()
		if err != nil {
			if errors.Is(err, io.EOF) {
				break loop
			}

			return err
		}

		switch rec.recType {
		case recEOF:
			break loop
		case recFILEPASS:
			// The records that follow are encrypted.
			enc, err := rec.parseFILEPASS()
			if err != nil {
				return err
			}

			keys, err := unlock(enc, password)
			if err != nil {
				return err
			}

			f.keys = keys
			rr.dec = newDecrypter(keys)
		case recBOUNDSHEET:
			offset, sheetType, name, err := rec.parseBOUNDSHEET()
			if err != nil {
				return err
			}

			// https://learn.microsoft.com/en-us/openspecs/office_file_formats/ms-xls/b9ec509a-235d-424e-871d-f8e721106501
			// Only include visible worksheets (sheetType == 0x00)
			if sheetType == 0x00 {
				sheets = append(sheets, Sheet{
					name:   name,
					offset: offset,
				})
			}
		case recSST:
			sst, err := rec.parseSST(rr)
			if err != nil {
				return err
			}

			f.sst = sst
		case recFORMAT:
			ifmt, code, err := rec.parseFORMAT()
			if err != nil {
				return err
			}

			if formats == nil {
				formats = make(map[uint16]string)
			}

			formats[ifmt] = code
		case recXF:
			ifmt, err := rec.parseXF()
			if err != nil {
				return err
			}

			xfFormats = append(xfFormats, ifmt)
		case recDATEMODE:
			is1904, err := rec.parseDATEMODE()
			if err != nil {
				return err
			}

			f.dateSystem1904 = is1904
		case recCOUNTRY:
			// The country of the system's regional settings, else the one
			// of Excel's user interface. A malformed record only loses the
			// language, so it is not an error.
			if ui, system, ok := rec.parseCOUNTRY(); ok {
				f.locale = localeOfCountry(system)
				if f.locale == localeDefault {
					f.locale = localeOfCountry(ui)
				}
				country = []uint16{system, ui}
			}
		}
	}

	f.sheets = sheets
	f.region = regionOfCountry(country...)

	// Many XF records share a number format: compile each one only once.
	compiled := make(map[uint16]*numFormat)
	f.xfFormats = make([]*numFormat, len(xfFormats))
	for i, ifmt := range xfFormats {
		nf, ok := compiled[ifmt]
		if !ok {
			nf = newNumFormat(formats, ifmt, f.locale, &f.region)
			compiled[ifmt] = nf
		}
		f.xfFormats[i] = nf
	}

	return nil
}
