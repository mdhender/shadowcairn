package mssql2000

import (
	"encoding/binary"
	"fmt"
)

// Record kinds from bits 1-3 of a record's first status byte.
const (
	RecordPrimary         = 0
	RecordForwarded       = 1
	RecordForwardingStub  = 2
	RecordIndex           = 3
	RecordBlobFragment    = 4
	RecordGhostIndex      = 5
	RecordGhostData       = 6
	recordHasNullBitmap   = 0x10
	recordHasVarColumns   = 0x20
	varOffsetComplexFlag  = 0x8000
	varOffsetMask         = 0x7fff
	recordFixedDataOffset = 4
)

// Record is a data row in the FixedVar format.
//
// The fixed-length columns are read by their byte offset from the start of
// the record (syscolumns.xoffset); the variable-length ones by their index.
type Record struct {
	Kind       int
	raw        []byte // from the record's first byte to its end
	fixedEnd   int
	nullBitmap []byte
	columns    int
	varCols    [][]byte
}

// RecordKind returns the kind of record from its first status byte.
func RecordKind(statusA byte) int { return int(statusA>>1) & 7 }

// ParseRecord parses the record that starts at off within page.
func ParseRecord(page []byte, off int) (*Record, error) {
	le := binary.LittleEndian
	if off+4 > len(page) {
		return nil, fmt.Errorf("record at %d: truncated header", off)
	}
	statusA := page[off]
	r := &Record{Kind: RecordKind(statusA)}
	r.fixedEnd = int(le.Uint16(page[off+2:]))
	pos := off + r.fixedEnd
	if r.fixedEnd < recordFixedDataOffset || pos+2 > len(page) {
		return nil, fmt.Errorf("record at %d: bad fixed-length end %d", off, r.fixedEnd)
	}
	r.columns = int(le.Uint16(page[pos:]))
	pos += 2
	if statusA&recordHasNullBitmap != 0 {
		n := (r.columns + 7) / 8
		if pos+n > len(page) {
			return nil, fmt.Errorf("record at %d: truncated null bitmap", off)
		}
		r.nullBitmap = page[pos : pos+n]
		pos += n
	}
	end := pos
	if statusA&recordHasVarColumns != 0 {
		if pos+2 > len(page) {
			return nil, fmt.Errorf("record at %d: truncated variable column count", off)
		}
		n := int(le.Uint16(page[pos:]))
		pos += 2
		start := pos + 2*n
		if start > len(page) {
			return nil, fmt.Errorf("record at %d: truncated variable column offsets", off)
		}
		for i := range n {
			e := off + int(le.Uint16(page[pos+2*i:])&varOffsetMask)
			if e < start || e > len(page) {
				return nil, fmt.Errorf("record at %d: variable column %d ends at %d, outside %d..%d", off, i, e, start, len(page))
			}
			r.varCols = append(r.varCols, page[start:e])
			start = e
		}
		end = start
	}
	r.raw = page[off:end]
	return r, nil
}

// Fixed returns n bytes of fixed-length data at xoffset from the record start.
func (r *Record) Fixed(xoffset, n int) ([]byte, error) {
	if xoffset < recordFixedDataOffset || xoffset+n > r.fixedEnd {
		return nil, fmt.Errorf("fixed column at %d+%d outside fixed data (ends at %d)", xoffset, n, r.fixedEnd)
	}
	return r.raw[xoffset : xoffset+n], nil
}

// Var returns variable-length column i (0-based), or nil if the record has
// fewer variable columns; trailing empty variable columns are not stored.
func (r *Record) Var(i int) []byte {
	if i < len(r.varCols) {
		return r.varCols[i]
	}
	return nil
}

// IsNull reports whether the null bitmap marks column ordinal i (0-based).
// Columns beyond the record's column count were added after the row was
// written and are NULL.
func (r *Record) IsNull(i int) bool {
	if i >= r.columns {
		return true
	}
	if r.nullBitmap == nil {
		return false
	}
	return r.nullBitmap[i/8]&(1<<(i%8)) != 0
}
