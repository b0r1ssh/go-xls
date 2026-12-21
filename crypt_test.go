package xls_test

import (
	"bytes"
	"crypto/md5"
	"crypto/rc4"
	"crypto/sha1"
	"encoding/binary"
	"errors"
	"strings"
	"testing"
	"time"
	"unicode/utf16"

	"github.com/b0r1ssh/go-xls"
)

// testPassword is not ASCII, to check that passwords are hashed as UTF-16.
const testPassword = "Sécret-2026"

var (
	testSalt     = []byte{0x8e, 0x1d, 0x52, 0x07, 0xf4, 0x33, 0xa0, 0x6b, 0x19, 0xc2, 0x7d, 0x45, 0xe8, 0x90, 0x2f, 0xb6}
	testVerifier = []byte("0123456789abcdef")
)

// encryptionScheme encrypts workbooks as Excel does.
type encryptionScheme struct {
	name string

	// filepass returns the body of the FILEPASS record of a workbook
	// encrypted with password, and the RC4 key of each 1024-byte block of
	// its Workbook stream.
	filepass func(password string) (body []byte, key func(block uint32) []byte)
}

var encryptionSchemes = []encryptionScheme{
	{"RC4", rc4Filepass},
	{"CryptoAPI 128-bit", cryptoAPIFilepass(128)},
	{"CryptoAPI 56-bit", cryptoAPIFilepass(56)},
	{"CryptoAPI 40-bit", cryptoAPIFilepass(40)},
	{"CryptoAPI default key size", cryptoAPIFilepass(0)},
}

func utf16le(s string) []byte {
	units := utf16.Encode([]rune(s))
	b := make([]byte, 0, 2*len(units))
	for _, u := range units {
		b = append(b, u16(u)...)
	}
	return b
}

func rc4Encrypt(key, data []byte) []byte {
	c, err := rc4.NewCipher(key)
	if err != nil {
		panic(err)
	}

	out := make([]byte, len(data))
	c.XORKeyStream(out, data)
	return out
}

// rc4Filepass encrypts with the RC4 encryption of Excel 97.
func rc4Filepass(password string) ([]byte, func(uint32) []byte) {
	h0 := md5.Sum(utf16le(password))

	var buf []byte
	for range 16 {
		buf = cat(buf, h0[:5], testSalt)
	}
	h1 := md5.Sum(buf)

	key := func(block uint32) []byte {
		h := md5.Sum(cat(h1[:5], u32(block)))
		return h[:]
	}

	hash := md5.Sum(testVerifier)
	verifier := rc4Encrypt(key(0), cat(testVerifier, hash[:]))
	return cat(u16(1), u16(1), u16(1), testSalt, verifier), key
}

// cryptoAPIFilepass encrypts with the RC4 encryption of the CryptoAPI and
// keys of keyBits bits, 40 if keyBits is 0.
func cryptoAPIFilepass(keyBits uint32) func(string) ([]byte, func(uint32) []byte) {
	return func(password string) ([]byte, func(uint32) []byte) {
		h0 := sha1.Sum(cat(testSalt, utf16le(password)))

		key := func(block uint32) []byte {
			h := sha1.Sum(cat(h0[:], u32(block)))
			if keyBits == 0 || keyBits == 40 {
				return cat(h[:5], make([]byte, 11))
			}
			return h[:keyBits/8]
		}

		hash := sha1.Sum(testVerifier)
		verifier := rc4Encrypt(key(0), cat(testVerifier, hash[:]))
		return cryptoAPIBody(cryptoAPIHeader(0x6801, 0x8004, keyBits), u32(16), testSalt, verifier[:16], u32(20), verifier[16:]), key
	}
}

// cryptoAPIHeader returns an EncryptionHeader.
func cryptoAPIHeader(alg, algHash, keyBits uint32) []byte {
	csp := utf16le("Microsoft Enhanced Cryptographic Provider v1.0\x00")
	return cat(u32(0x04), u32(0), u32(alg), u32(algHash), u32(keyBits), u32(1), u32(0), u32(0), csp)
}

// cryptoAPIBody returns the body of a FILEPASS record of the CryptoAPI
// encryption with header and an EncryptionVerifier made of verifier.
func cryptoAPIBody(header []byte, verifier ...[]byte) []byte {
	return cat(u16(1), u16(4), u16(2), u32(0x04), u32(uint32(len(header))), header, cat(verifier...))
}

// encryptStream encrypts the records of stream that follow its FILEPASS
// record, as Excel does: the stream is encrypted in blocks of 1024 bytes,
// each with the RC4 key that key gives, except for the headers of the
// records, the BOF and FILEPASS records, and the offset of the sheet of the
// BOUNDSHEET records.
func encryptStream(stream []byte, key func(block uint32) []byte) []byte {
	keystream := make([]byte, len(stream))
	for start := 0; start < len(stream); start += 1024 {
		block := keystream[start:min(start+1024, len(stream))]
		copy(block, rc4Encrypt(key(uint32(start/1024)), block))
	}

	out := bytes.Clone(stream)
	encrypting := false
	for pos := 0; pos+4 <= len(out); {
		recType := binary.LittleEndian.Uint16(out[pos:])
		body := pos + 4
		end := body + int(binary.LittleEndian.Uint16(out[pos+2:]))

		start := body
		switch recType {
		case recBOF, recFILEPASS:
			start = end
		case recBOUNDSHEET:
			start = body + 4
		}

		if encrypting {
			for i := start; i < end; i++ {
				out[i] ^= keystream[i]
			}
		}

		if recType == recFILEPASS {
			encrypting = true
		}
		pos = end
	}
	return out
}

// bof returns the BOF record that starts the globals of a workbook, of
// type 0x0005, or a worksheet, of type 0x0010.
func bof(substream uint16) []byte {
	return record(recBOF, u16(0x0600), u16(substream), make([]byte, 12))
}

// encryptedWorkbook returns a compound file holding a workbook with globals
// and sheet, encrypted with password, whose FILEPASS record has body.
func encryptedWorkbook(t *testing.T, body []byte, key func(uint32) []byte, globals, sheet [][]byte) []byte {
	t.Helper()

	globals = append([][]byte{bof(0x0005), record(recFILEPASS, body)}, globals...)
	sheet = append([][]byte{bof(0x0010)}, sheet...)
	return compoundFile(t, "Workbook", encryptStream(workbookStream(globals, sheet), key))
}

// longString is long enough for the SST record to need a CONTINUE record
// and to span several blocks of the encryption.
var longString = strings.Repeat("chiffré ", 400)

// testWorkbookContent returns the globals and the sheet of a workbook that
// spans many blocks of the encryption: strings in an SST record and its
// CONTINUE record, a date, and many numbers.
func testWorkbookContent() (globals, sheet [][]byte) {
	long := utf16le(longString)
	globals = [][]byte{
		xf(0), xf(14),
		record(recSST, u32(2), u32(2),
			u16(5), []byte{0}, []byte("hello"),
			u16(uint16(len(long)/2)), []byte{1}, long[:2000]),
		record(recCONTINUE, []byte{1}, long[2000:]),
	}

	sheet = make([][]byte, 0, 3+300)
	sheet = append(sheet,
		record(recLABELSST, cell(0, 0, 0), u32(0)),
		record(recLABELSST, cell(0, 1, 0), u32(1)),
		record(recNUMBER, cell(1, 0, 1), f64(45306)),
	)
	for row := range uint16(300) {
		sheet = append(sheet, record(recNUMBER, cell(row+2, 0, 0), f64(float64(row))))
	}
	return globals, sheet
}

// checkTestWorkbook checks that f holds what testWorkbookContent writes.
func checkTestWorkbook(t *testing.T, f *xls.File) {
	t.Helper()

	if names := f.SheetNames(); len(names) != 1 || names[0] != testSheet {
		t.Fatalf("SheetNames() = %q, want [%q]", names, testSheet)
	}

	cells := readCells(t, f, testSheet)
	want := make([]xls.Cell, 0, 3+300)
	want = append(want,
		xls.Cell{Column: "A", Index: 0, Type: xls.TypeString, Value: "hello"},
		xls.Cell{Column: "B", Index: 1, Type: xls.TypeString, Value: longString},
		xls.Cell{Column: "A", Index: 0, Type: xls.TypeDate, Value: time.Date(2024, time.January, 15, 0, 0, 0, 0, time.UTC)},
	)
	for row := range 300 {
		want = append(want, xls.Cell{Column: "A", Index: 0, Type: xls.TypeNumeric, Value: float64(row)})
	}
	assertCells(t, cells, want)

	if got := f.FormattedValue(cells[2]); got != "1/15/2024" {
		t.Errorf("FormattedValue(date) = %q, want %q", got, "1/15/2024")
	}
}

func TestXLSOpenEncrypted(t *testing.T) {
	t.Parallel()

	globals, sheet := testWorkbookContent()

	for _, scheme := range encryptionSchemes {
		t.Run(scheme.name, func(t *testing.T) {
			t.Parallel()

			body, key := scheme.filepass(testPassword)
			data := encryptedWorkbook(t, body, key, globals, sheet)

			t.Run("right password", func(t *testing.T) {
				t.Parallel()

				f, err := xls.OpenReader(bytes.NewReader(data), xls.WithPassword(testPassword))
				if err != nil {
					t.Fatalf("failed to open encrypted workbook: %v", err)
				}
				checkTestWorkbook(t, f)
			})

			t.Run("no password", func(t *testing.T) {
				t.Parallel()

				_, err := xls.OpenReader(bytes.NewReader(data))
				if !errors.Is(err, xls.ErrPasswordRequired) {
					t.Fatalf("got error %v, want %v", err, xls.ErrPasswordRequired)
				}
			})

			t.Run("empty password", func(t *testing.T) {
				t.Parallel()

				_, err := xls.OpenReader(bytes.NewReader(data), xls.WithPassword(""))
				if !errors.Is(err, xls.ErrPasswordRequired) {
					t.Fatalf("got error %v, want %v", err, xls.ErrPasswordRequired)
				}
			})

			t.Run("wrong password", func(t *testing.T) {
				t.Parallel()

				_, err := xls.OpenReader(bytes.NewReader(data), xls.WithPassword("secret-2026"))
				if !errors.Is(err, xls.ErrIncorrectPassword) {
					t.Fatalf("got error %v, want %v", err, xls.ErrIncorrectPassword)
				}
			})

			t.Run("default password", func(t *testing.T) {
				t.Parallel()

				body, key := scheme.filepass("VelvetSweatshop")
				data := encryptedWorkbook(t, body, key, globals, sheet)

				for _, opts := range [][]xls.Option{nil, {xls.WithPassword(testPassword)}} {
					f, err := xls.OpenReader(bytes.NewReader(data), opts...)
					if err != nil {
						t.Fatalf("failed to open workbook encrypted with the default password: %v", err)
					}
					checkTestWorkbook(t, f)
				}
			})
		})
	}
}

func TestXLSOpenEncryptedTestdata(t *testing.T) {
	t.Parallel()

	// encrypted.xls was saved by LibreOffice with the password Sécret-2026.
	f, err := xls.OpenFile("testdata/encrypted.xls", xls.WithPassword(testPassword))
	if err != nil {
		t.Fatalf("failed to open encrypted.xls: %v", err)
	}

	if names := f.SheetNames(); len(names) != 2 || names[0] != "Données" || names[1] != "Notes" {
		t.Fatalf("SheetNames() = %q, want [Données Notes]", names)
	}

	cells := readCells(t, f, "Données")
	if len(cells) != 2*301 {
		t.Fatalf("got %d cells, want %d", len(cells), 2*301)
	}

	want := []xls.Cell{
		{Column: "A", Index: 0, Type: xls.TypeString, Value: "Nom"},
		{Column: "B", Index: 1, Type: xls.TypeString, Value: "Montant"},
		{Column: "A", Index: 0, Type: xls.TypeString, Value: "Article n°1"},
		{Column: "B", Index: 1, Type: xls.TypeNumeric, Value: 1.5},
	}
	assertCells(t, cells[:4], want)

	last := cells[len(cells)-2:]
	assertCells(t, last, []xls.Cell{
		{Column: "A", Index: 0, Type: xls.TypeString, Value: "Article n°300"},
		{Column: "B", Index: 1, Type: xls.TypeNumeric, Value: 450.0},
	})

	notes := readCells(t, f, "Notes")
	assertCells(t, notes, []xls.Cell{
		{Column: "A", Index: 0, Type: xls.TypeDate, Value: time.Date(2024, time.January, 15, 0, 0, 0, 0, time.UTC)},
	})
	if got := f.FormattedValue(notes[0]); got != "2024-01-15" {
		t.Errorf("FormattedValue(date) = %q, want %q", got, "2024-01-15")
	}

	if _, err := xls.OpenFile("testdata/encrypted.xls"); !errors.Is(err, xls.ErrPasswordRequired) {
		t.Fatalf("got error %v, want %v", err, xls.ErrPasswordRequired)
	}
}

func TestXLSOpenNotEncryptedWithPassword(t *testing.T) {
	t.Parallel()

	f, err := xls.OpenFile("testdata/string.xls", xls.WithPassword(testPassword))
	if err != nil {
		t.Fatalf("failed to open workbook: %v", err)
	}

	if len(f.SheetNames()) == 0 {
		t.Fatalf("expected sheets")
	}
}

func TestXLSOpenEncryptedErrors(t *testing.T) {
	t.Parallel()

	rc4Body, _ := rc4Filepass(testPassword)
	verifier := cat(u32(16), testSalt, testVerifier, u32(20), make([]byte, 20))

	tests := []struct {
		name string
		body []byte
		// unsupported says whether the error is ErrUnsupportedEncryption,
		// else it is a malformed record.
		unsupported bool
	}{
		{"XOR obfuscation", cat(u16(0), u16(0x1234), u16(0x5678)), true},
		{"unknown method", cat(u16(2), u16(1), u16(1)), true},
		{"unknown RC4 version", cat(u16(1), u16(1), u16(2), rc4Body[6:]), true},
		{"unknown CryptoAPI version", cat(u16(1), u16(5), u16(2), rc4Body[6:]), true},
		{"CryptoAPI AES", cryptoAPIBody(cryptoAPIHeader(0x660E, 0x8004, 128), verifier), true},
		{"CryptoAPI MD5", cryptoAPIBody(cryptoAPIHeader(0x6801, 0x8003, 128), verifier), true},
		{"CryptoAPI key too long", cryptoAPIBody(cryptoAPIHeader(0x6801, 0x8004, 256), verifier), true},
		{"CryptoAPI key too short", cryptoAPIBody(cryptoAPIHeader(0x6801, 0x8004, 32), verifier), true},
		{"CryptoAPI key not in bytes", cryptoAPIBody(cryptoAPIHeader(0x6801, 0x8004, 44), verifier), true},

		{"empty", nil, false},
		{"truncated version", cat(u16(1), u16(1)), false},
		{"truncated RC4 header", rc4Body[:len(rc4Body)-1], false},
		{"truncated CryptoAPI header", cat(u16(1), u16(4), u16(2), u32(0x04)), false},
		{"CryptoAPI header too small", cryptoAPIBody(make([]byte, 16), verifier), false},
		{"CryptoAPI header too large", cat(u16(1), u16(4), u16(2), u32(0x04), u32(1000), cryptoAPIHeader(0x6801, 0x8004, 128)), false},
		{"truncated CryptoAPI verifier", cryptoAPIBody(cryptoAPIHeader(0x6801, 0x8004, 128), verifier[:59]), false},
		{"CryptoAPI salt size", cryptoAPIBody(cryptoAPIHeader(0x6801, 0x8004, 128), u32(15), verifier[4:]), false},
		{"CryptoAPI verifier hash size", cryptoAPIBody(cryptoAPIHeader(0x6801, 0x8004, 128), verifier[:36], u32(16), verifier[40:]), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			data := compoundFile(t, "Workbook", workbookStream([][]byte{bof(0x0005), record(recFILEPASS, tt.body)}, nil))
			_, err := xls.OpenReader(bytes.NewReader(data), xls.WithPassword(testPassword))
			if err == nil {
				t.Fatalf("expected an error")
			}

			if got := errors.Is(err, xls.ErrUnsupportedEncryption); got != tt.unsupported {
				t.Fatalf("got error %v, unsupported = %v, want %v", err, got, tt.unsupported)
			}

			if errors.Is(err, xls.ErrPasswordRequired) || errors.Is(err, xls.ErrIncorrectPassword) {
				t.Fatalf("got error %v, want no password error", err)
			}
		})
	}

	t.Run("short BOUNDSHEET", func(t *testing.T) {
		t.Parallel()

		body, key := rc4Filepass(testPassword)
		stream := cat(bof(0x0005), record(recFILEPASS, body), record(recBOUNDSHEET, u16(0)), record(recEOF))
		data := compoundFile(t, "Workbook", encryptStream(stream, key))
		if _, err := xls.OpenReader(bytes.NewReader(data), xls.WithPassword(testPassword)); err == nil {
			t.Fatalf("expected an error")
		}
	})
}
