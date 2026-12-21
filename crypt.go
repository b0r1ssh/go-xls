package xls

import (
	"bytes"
	"crypto/md5"
	"crypto/rc4"
	"crypto/sha1"
	"encoding/binary"
	"errors"
	"fmt"
	"unicode/utf16"
)

// Errors returned by OpenFile and OpenReader for a workbook encrypted with
// a password to open.
var (
	// ErrPasswordRequired means that the workbook is encrypted and that no
	// password was given with WithPassword.
	ErrPasswordRequired = errors.New("xls: workbook is encrypted, a password is required")

	// ErrIncorrectPassword means that the password given with WithPassword
	// does not open the workbook.
	ErrIncorrectPassword = errors.New("xls: incorrect password")

	// ErrUnsupportedEncryption means that the workbook is encrypted with a
	// method this package cannot decrypt, such as XOR obfuscation.
	ErrUnsupportedEncryption = errors.New("xls: unsupported encryption")
)

// defaultPassword is the password Excel encrypts a workbook with when it
// has no password to open, and the one it tries before asking for one
// (MS-XLS 2.2.10, Encryption).
const defaultPassword = "VelvetSweatshop"

// encryptionBlockSize is the size of the blocks of the Workbook stream that
// are each encrypted with a key of their own.
const encryptionBlockSize = 1024

// encryption is how a FILEPASS record says the workbook is encrypted.
type encryption interface {
	// unlock returns the keys of the workbook, and whether password is the
	// one that opens it.
	unlock(password string) (blockKeys, bool)
}

// blockKeys gives the RC4 key of each block of the Workbook stream.
type blockKeys interface {
	key(block uint32) []byte
}

// parseFILEPASS reads how the workbook is encrypted (MS-XLS 2.4.117,
// FilePass).
func (rec biffRecord) parseFILEPASS() (encryption, error) {
	if len(rec.data) < 2 {
		return nil, errors.New("malformed FILEPASS record")
	}

	switch method := binary.LittleEndian.Uint16(rec.data[0:2]); method {
	case 0x0000:
		return nil, fmt.Errorf("%w: XOR obfuscation", ErrUnsupportedEncryption)
	case 0x0001:
	default:
		return nil, fmt.Errorf("%w: method 0x%04X", ErrUnsupportedEncryption, method)
	}

	if len(rec.data) < 6 {
		return nil, errors.New("malformed FILEPASS record")
	}

	major := binary.LittleEndian.Uint16(rec.data[2:4])
	minor := binary.LittleEndian.Uint16(rec.data[4:6])
	switch {
	case major == 1 && minor == 1:
		return parseRC4Encryption(rec.data[6:])
	case major >= 2 && major <= 4 && minor == 2:
		return parseCryptoAPIEncryption(rec.data[6:])
	}

	return nil, fmt.Errorf("%w: RC4 version %d.%d", ErrUnsupportedEncryption, major, minor)
}

// unlock returns the keys of an encrypted workbook: those of password, or
// else those of the default password, for a workbook with no password to
// open.
func unlock(enc encryption, password string) (blockKeys, error) {
	if password != "" {
		if keys, ok := enc.unlock(password); ok {
			return keys, nil
		}
	}

	if keys, ok := enc.unlock(defaultPassword); ok {
		return keys, nil
	}

	if password == "" {
		return nil, ErrPasswordRequired
	}
	return nil, ErrIncorrectPassword
}

// rc4Encryption is the RC4 encryption of Excel 97, which later versions
// call "Office 97/2000 compatible" (MS-OFFCRYPTO 2.3.6, Office Binary
// Document RC4 Encryption).
type rc4Encryption struct {
	salt         [16]byte
	verifier     [16]byte
	verifierHash [16]byte
}

func parseRC4Encryption(data []byte) (rc4Encryption, error) {
	var enc rc4Encryption
	if len(data) < 48 {
		return enc, errors.New("malformed FILEPASS record: truncated RC4 header")
	}

	copy(enc.salt[:], data[0:16])
	copy(enc.verifier[:], data[16:32])
	copy(enc.verifierHash[:], data[32:48])
	return enc, nil
}

// unlock derives the keys of password: the MD5 hash of the password, cut to
// 40 bits, is hashed with the salt into the base of the keys of the blocks
// (MS-OFFCRYPTO 2.3.6.2).
func (e rc4Encryption) unlock(password string) (blockKeys, bool) {
	h0 := md5.Sum(utf16LE(password))

	buf := make([]byte, 0, 16*(5+len(e.salt)))
	for range 16 {
		buf = append(buf, h0[:5]...)
		buf = append(buf, e.salt[:]...)
	}
	h1 := md5.Sum(buf)

	var keys rc4Keys
	copy(keys[:], h1[:5])

	verifier, hash := decryptVerifier(keys.key(0), e.verifier[:], e.verifierHash[:])
	sum := md5.Sum(verifier)
	return keys, bytes.Equal(sum[:], hash)
}

// rc4Keys is the base of the keys of the RC4 encryption.
type rc4Keys [5]byte

func (k rc4Keys) key(block uint32) []byte {
	h := md5.Sum(binary.LittleEndian.AppendUint32(k[:], block))
	return h[:]
}

// cryptoAPIEncryption is the RC4 encryption of the CryptoAPI, which later
// versions of Excel use (MS-OFFCRYPTO 2.3.5, Office Binary Document RC4
// CryptoAPI Encryption).
type cryptoAPIEncryption struct {
	// keySize is the length of the keys, in bytes.
	keySize      int
	salt         [16]byte
	verifier     [16]byte
	verifierHash [20]byte
}

const (
	algRC4  = 0x6801
	algSHA1 = 0x8004
)

// parseCryptoAPIEncryption reads an EncryptionHeader followed by an
// EncryptionVerifier (MS-OFFCRYPTO 2.3.2 and 2.3.3).
func parseCryptoAPIEncryption(data []byte) (cryptoAPIEncryption, error) {
	var enc cryptoAPIEncryption
	if len(data) < 8 {
		return enc, errors.New("malformed FILEPASS record: truncated CryptoAPI header")
	}

	headerSize := binary.LittleEndian.Uint32(data[4:8])
	data = data[8:]
	if headerSize < 20 || headerSize > uint32(len(data)) {
		return enc, errors.New("malformed FILEPASS record: invalid CryptoAPI header size")
	}

	header, verifier := data[:headerSize], data[headerSize:]
	if alg := binary.LittleEndian.Uint32(header[8:12]); alg != 0 && alg != algRC4 {
		return enc, fmt.Errorf("%w: CryptoAPI algorithm 0x%04X", ErrUnsupportedEncryption, alg)
	}
	if alg := binary.LittleEndian.Uint32(header[12:16]); alg != 0 && alg != algSHA1 {
		return enc, fmt.Errorf("%w: CryptoAPI hash algorithm 0x%04X", ErrUnsupportedEncryption, alg)
	}

	keyBits := binary.LittleEndian.Uint32(header[16:20])
	if keyBits == 0 {
		keyBits = 40
	}
	if keyBits < 40 || keyBits > 128 || keyBits%8 != 0 {
		return enc, fmt.Errorf("%w: CryptoAPI key of %d bits", ErrUnsupportedEncryption, keyBits)
	}
	enc.keySize = int(keyBits / 8)

	// SaltSize (4), Salt (16), EncryptedVerifier (16), VerifierHashSize
	// (4) and EncryptedVerifierHash (20).
	if len(verifier) < 60 ||
		binary.LittleEndian.Uint32(verifier[0:4]) != 16 ||
		binary.LittleEndian.Uint32(verifier[36:40]) != 20 {
		return enc, errors.New("malformed FILEPASS record: invalid CryptoAPI verifier")
	}

	copy(enc.salt[:], verifier[4:20])
	copy(enc.verifier[:], verifier[20:36])
	copy(enc.verifierHash[:], verifier[40:60])
	return enc, nil
}

// unlock derives the keys of password: the SHA-1 hash of the salt and the
// password is the base of the keys of the blocks (MS-OFFCRYPTO 2.3.5.2).
func (e cryptoAPIEncryption) unlock(password string) (blockKeys, bool) {
	keys := cryptoAPIKeys{
		h0:      sha1.Sum(append(e.salt[:], utf16LE(password)...)),
		keySize: e.keySize,
	}

	verifier, hash := decryptVerifier(keys.key(0), e.verifier[:], e.verifierHash[:])
	sum := sha1.Sum(verifier)
	return keys, bytes.Equal(sum[:], hash)
}

// cryptoAPIKeys is the base of the keys of the CryptoAPI encryption.
type cryptoAPIKeys struct {
	h0      [sha1.Size]byte
	keySize int
}

func (k cryptoAPIKeys) key(block uint32) []byte {
	h := sha1.Sum(binary.LittleEndian.AppendUint32(k.h0[:], block))
	if k.keySize == 5 {
		// As the CryptoAPI does, a 40-bit key is padded with zeros to 128
		// bits.
		key := make([]byte, 16)
		copy(key, h[:5])
		return key
	}
	return h[:k.keySize]
}

// decryptVerifier decrypts the verifier of a password and its hash, which
// are encrypted one after the other with the key of the first block.
func decryptVerifier(key, verifier, hash []byte) (plainVerifier, plainHash []byte) {
	out := append(bytes.Clone(verifier), hash...)
	newRC4(key).XORKeyStream(out, out)
	return out[:len(verifier)], out[len(verifier):]
}

// utf16LE returns s encoded in UTF-16LE, the encoding of the passwords the
// keys are derived from.
func utf16LE(s string) []byte {
	units := utf16.Encode([]rune(s))
	b := make([]byte, 0, 2*len(units))
	for _, u := range units {
		b = binary.LittleEndian.AppendUint16(b, u)
	}
	return b
}

// newRC4 returns an RC4 cipher keyed with key. The keys are 5 to 20 bytes
// long, and rc4.NewCipher only refuses empty keys and keys longer than 256
// bytes.
func newRC4(key []byte) *rc4.Cipher {
	c, err := rc4.NewCipher(key)
	if err != nil {
		panic(err)
	}
	return c
}

// decrypter decrypts the records of an encrypted Workbook stream as they
// are read. The stream is encrypted as a whole, in blocks of 1024 bytes,
// each with its own key, but the headers of the records and some records
// are left as they are: they use up the bytes of the key stream all the
// same (MS-XLS 2.2.10, Encryption).
type decrypter struct {
	keys blockKeys

	// cipher is keyed for block, and its next byte of key stream is the
	// one of offset pos in the block. It is nil until the first record.
	cipher *rc4.Cipher
	block  int64
	pos    int64
}

func newDecrypter(keys blockKeys) *decrypter {
	return &decrypter{keys: keys}
}

// decryptRecord decrypts in place data, the body of a record of type
// recType that starts at offset off of the stream.
func (d *decrypter) decryptRecord(recType uint16, data []byte, off int64) {
	switch recType {
	case recBOF, recFILEPASS, recUSREXCL, recFILELOCK, recINTERFACEHDR, recRRDINFO, recRRDHEAD:
		return
	case recBOUNDSHEET:
		// The offset of the sheet's BOF record is not encrypted.
		if len(data) <= 4 {
			return
		}
		data, off = data[4:], off+4
	}

	for len(data) > 0 {
		block, pos := off/encryptionBlockSize, off%encryptionBlockSize
		if d.cipher == nil || block != d.block || pos < d.pos {
			d.cipher = newRC4(d.keys.key(uint32(block)))
			d.block, d.pos = block, 0
		}
		d.skip(pos - d.pos)

		n := min(int64(len(data)), encryptionBlockSize-pos)
		d.cipher.XORKeyStream(data[:n], data[:n])
		d.pos = pos + n
		data, off = data[n:], off+n
	}
}

// skip discards n bytes of the key stream.
func (d *decrypter) skip(n int64) {
	var scratch [64]byte
	for n > 0 {
		m := min(n, int64(len(scratch)))
		d.cipher.XORKeyStream(scratch[:m], scratch[:m])
		n -= m
	}
}
