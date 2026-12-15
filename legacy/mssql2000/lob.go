package mssql2000

import (
	"encoding/binary"
	"fmt"
)

// Text/image fragment types, from the 2-byte type at offset 12 of a blob
// fragment record (after status, length and the 8-byte blob ID).
const (
	blobSmallRoot          = 0
	blobData               = 3
	blobLargeRoot          = 4
	blobNull               = 8
	blobHeaderLen          = 14
	blobSmallRootHeaderLen = 20 // 14-byte common header + 2-byte size + 4-byte reserved
)

// ReadLOB returns the bytes of the text, ntext or image value that ptr
// points to.
func (b *Backup) ReadLOB(ptr TextPointer) ([]byte, error) {
	return b.readFragment(ptr.Page, ptr.Slot, 0)
}

func (b *Backup) readFragment(pageID uint32, slot uint16, depth int) ([]byte, error) {
	if depth > 8 {
		return nil, fmt.Errorf("text tree deeper than %d at page %d slot %d", depth, pageID, slot)
	}
	p, err := b.Page(pageID)
	if err != nil {
		return nil, err
	}
	off, err := p.Slot(int(slot))
	if err != nil {
		return nil, err
	}
	if off == 0 {
		return nil, fmt.Errorf("text fragment at page %d slot %d is deleted", pageID, slot)
	}
	le := binary.LittleEndian
	rec := p.Data[off:]
	if len(rec) < blobHeaderLen || RecordKind(rec[0]) != RecordBlobFragment {
		return nil, fmt.Errorf("page %d slot %d is not a text fragment", pageID, slot)
	}
	length := int(le.Uint16(rec[2:]))
	if length < blobHeaderLen || length > len(rec) {
		return nil, fmt.Errorf("text fragment at page %d slot %d has bad length %d", pageID, slot, length)
	}
	switch kind := le.Uint16(rec[12:]); kind {
	case blobSmallRoot:
		n := int(le.Uint16(rec[14:]))
		if blobSmallRootHeaderLen+n > length {
			return nil, fmt.Errorf("small text root at page %d slot %d: size %d exceeds record", pageID, slot, n)
		}
		return append([]byte(nil), rec[blobSmallRootHeaderLen:blobSmallRootHeaderLen+n]...), nil
	case blobData:
		return append([]byte(nil), rec[blobHeaderLen:length]...), nil
	case blobLargeRoot:
		// Links follow at offset 24: a cumulative byte count and the RID
		// (page, file, slot) of each child. Level 0 children are data.
		links, level := int(le.Uint16(rec[16:])), le.Uint16(rec[18:])
		if level != 0 {
			return nil, fmt.Errorf("text root at page %d slot %d has level %d; only level 0 is supported", pageID, slot, level)
		}
		var out []byte
		for i := range links {
			e := rec[24+12*i:]
			end := int(le.Uint32(e))
			chunk, err := b.readFragment(le.Uint32(e[4:]), le.Uint16(e[10:]), depth+1)
			if err != nil {
				return nil, err
			}
			if want := end - len(out); len(chunk) != want {
				return nil, fmt.Errorf("text root at page %d slot %d: link %d has %d bytes, root says %d", pageID, slot, i, len(chunk), want)
			}
			out = append(out, chunk...)
		}
		return out, nil
	case blobNull:
		return nil, nil
	default:
		return nil, fmt.Errorf("text fragment at page %d slot %d has unknown type %d", pageID, slot, kind)
	}
}
