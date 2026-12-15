package mssql2000

import (
	"encoding/binary"
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"
)

// Type codes from syscolumns.xtype.
const (
	xtImage            = 34
	xtText             = 35
	xtUniqueIdentifier = 36
	xtTinyInt          = 48
	xtSmallInt         = 52
	xtInt              = 56
	xtSmallDateTime    = 58
	xtReal             = 59
	xtMoney            = 60
	xtDateTime         = 61
	xtFloat            = 62
	xtSQLVariant       = 98
	xtNText            = 99
	xtBit              = 104
	xtDecimal          = 106
	xtNumeric          = 108
	xtSmallMoney       = 122
	xtBigInt           = 127
	xtVarBinary        = 165
	xtVarChar          = 167
	xtBinary           = 173
	xtChar             = 175
	xtTimestamp        = 189
	xtNVarChar         = 231
	xtNChar            = 239
)

var typeNames = map[uint8]string{
	xtImage: "image", xtText: "text", xtUniqueIdentifier: "uniqueidentifier",
	xtTinyInt: "tinyint", xtSmallInt: "smallint", xtInt: "int",
	xtSmallDateTime: "smalldatetime", xtReal: "real", xtMoney: "money",
	xtDateTime: "datetime", xtFloat: "float", xtSQLVariant: "sql_variant",
	xtNText: "ntext", xtBit: "bit", xtDecimal: "decimal", xtNumeric: "numeric",
	xtSmallMoney: "smallmoney", xtBigInt: "bigint", xtVarBinary: "varbinary",
	xtVarChar: "varchar", xtBinary: "binary", xtChar: "char",
	xtTimestamp: "timestamp", xtNVarChar: "nvarchar", xtNChar: "nchar",
}

// IsLOB reports whether values are stored off-row behind a text pointer.
func (c Column) IsLOB() bool {
	return c.XType == xtText || c.XType == xtNText || c.XType == xtImage
}

// TextPointer locates a text, ntext or image value's root fragment.
type TextPointer struct {
	Page uint32
	File uint16
	Slot uint16
}

// Money is a money or smallmoney value in units of 1/10000.
type Money int64

func (m Money) String() string {
	sign := ""
	v := int64(m)
	if v < 0 {
		sign, v = "-", -v
	}
	return fmt.Sprintf("%s%d.%04d", sign, v/10000, v%10000)
}

var sqlEpoch = time.Date(1900, 1, 1, 0, 0, 0, 0, time.UTC)

func decodeValue(rec *Record, c Column) (any, error) {
	if c.Nullable && rec.IsNull(c.ColID-1) {
		return nil, nil
	}
	var b []byte
	if c.XOffset < 0 {
		b = rec.Var(-c.XOffset - 1)
	} else {
		n := c.Length
		if c.XType == xtBit {
			n = 1
		}
		var err error
		if b, err = rec.Fixed(c.XOffset, n); err != nil {
			return nil, err
		}
	}
	le := binary.LittleEndian
	switch c.XType {
	case xtTinyInt:
		return int64(b[0]), nil
	case xtSmallInt:
		return int64(int16(le.Uint16(b))), nil
	case xtInt:
		return int64(int32(le.Uint32(b))), nil
	case xtBigInt:
		return int64(le.Uint64(b)), nil
	case xtBit:
		return b[0]&(1<<c.BitPos) != 0, nil
	case xtReal:
		// Widen via the shortest decimal form so 0.1 stays 0.1, not 0.10000000149.
		f := math.Float32frombits(le.Uint32(b))
		return strconv.ParseFloat(strconv.FormatFloat(float64(f), 'g', -1, 32), 64)
	case xtFloat:
		return math.Float64frombits(le.Uint64(b)), nil
	case xtMoney:
		return Money(int64(int32(le.Uint32(b)))<<32 | int64(le.Uint32(b[4:]))), nil
	case xtSmallMoney:
		return Money(int32(le.Uint32(b))), nil
	case xtDateTime:
		ticks, days := int64(le.Uint32(b)), int64(int32(le.Uint32(b[4:])))
		return sqlEpoch.AddDate(0, 0, int(days)).Add(time.Duration(ticks) * time.Second / 300), nil
	case xtSmallDateTime:
		minutes, days := int(le.Uint16(b)), int(le.Uint16(b[2:]))
		return sqlEpoch.AddDate(0, 0, days).Add(time.Duration(minutes) * time.Minute), nil
	case xtDecimal, xtNumeric:
		return decodeDecimal(b, c.Scale), nil
	case xtChar, xtVarChar:
		return DecodeCP1252(b), nil
	case xtNChar, xtNVarChar:
		return decodeUTF16(b), nil
	case xtUniqueIdentifier:
		return fmt.Sprintf("%08X-%04X-%04X-%X-%X", le.Uint32(b), le.Uint16(b[4:]), le.Uint16(b[6:]), b[8:10], b[10:16]), nil
	case xtText, xtNText, xtImage:
		if len(b) == 0 {
			return nil, nil
		}
		if len(b) != 16 {
			return nil, fmt.Errorf("text pointer is %d bytes, want 16", len(b))
		}
		return TextPointer{Page: le.Uint32(b[8:]), File: le.Uint16(b[12:]), Slot: le.Uint16(b[14:])}, nil
	default: // binary, varbinary, timestamp, sql_variant
		return append([]byte(nil), b...), nil
	}
}

// decodeDecimal formats a decimal/numeric value: a sign byte (1 = positive)
// followed by a little-endian unsigned integer of the unscaled value.
func decodeDecimal(b []byte, scale int) string {
	digits := make([]byte, len(b)-1)
	for i, v := range b[1:] {
		digits[len(digits)-1-i] = v
	}
	s := new(big.Int).SetBytes(digits).String()
	if scale > 0 {
		if len(s) <= scale {
			s = strings.Repeat("0", scale-len(s)+1) + s
		}
		s = s[:len(s)-scale] + "." + s[len(s)-scale:]
	}
	if b[0] == 0 {
		s = "-" + s
	}
	return s
}

func decodeUTF16(b []byte) string {
	u := make([]uint16, len(b)/2)
	for i := range u {
		u[i] = binary.LittleEndian.Uint16(b[2*i:])
	}
	return string(utf16.Decode(u))
}

// cp1252High maps bytes 0x80-0x9F, where Windows-1252 differs from Latin-1.
var cp1252High = [32]rune{
	'€', 0x81, '‚', 'ƒ', '„', '…', '†', '‡', 'ˆ', '‰', 'Š', '‹', 'Œ', 0x8D, 'Ž', 0x8F,
	0x90, '‘', '’', '“', '”', '•', '–', '—', '˜', '™', 'š', '›', 'œ', 0x9D, 'ž', 'Ÿ',
}

// DecodeCP1252 decodes Windows-1252 text, the encoding of the legacy database and of
// players' move files.
func DecodeCP1252(b []byte) string {
	var sb strings.Builder
	sb.Grow(len(b))
	for _, c := range b {
		if c >= 0x80 && c < 0xA0 {
			sb.WriteRune(cp1252High[c-0x80])
		} else {
			sb.WriteRune(rune(c))
		}
	}
	return sb.String()
}
