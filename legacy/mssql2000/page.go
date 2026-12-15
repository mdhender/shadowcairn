// Package mssql2000 reads tables out of a Microsoft SQL Server 2000 full
// database backup (.BAK) without a SQL Server instance.
//
// It understands only what a full backup of a single-file database needs:
// 8 KB data pages, the system catalog, in-row values, and text/image chains.
package mssql2000

import (
	"encoding/binary"
	"fmt"
)

const PageSize = 8192

// Page types from the page header's m_type field.
const (
	PageData       = 1
	PageIndex      = 2
	PageTextMix    = 3
	PageTextTree   = 4
	PageGAM        = 8
	PageSGAM       = 9
	PageIAM        = 10
	PagePFS        = 11
	PageBoot       = 13
	PageFileHeader = 15
	PageDiffMap    = 16
	PageMLMap      = 17
)

const flagTornBits = 0x100

// Header is the 96-byte page header.
type Header struct {
	Type      uint8
	Level     uint8
	FlagBits  uint16
	IndexID   uint16
	PrevPage  uint32
	NextPage  uint32
	SlotCount uint16
	ObjectID  int32
	FreeData  uint16
	PageID    uint32
	FileID    uint16
	TornBits  uint32
}

// Page is one 8 KB database page, with torn-page bits already restored.
type Page struct {
	Header
	Data []byte
}

func parseHeader(b []byte) Header {
	le := binary.LittleEndian
	return Header{
		Type:      b[1],
		Level:     b[3],
		FlagBits:  le.Uint16(b[4:]),
		IndexID:   le.Uint16(b[6:]),
		PrevPage:  le.Uint32(b[8:]),
		NextPage:  le.Uint32(b[16:]),
		SlotCount: le.Uint16(b[22:]),
		ObjectID:  int32(le.Uint32(b[24:])),
		FreeData:  le.Uint16(b[30:]),
		PageID:    le.Uint32(b[32:]),
		FileID:    le.Uint16(b[36:]),
		TornBits:  le.Uint32(b[60:]),
	}
}

func knownPageType(t uint8) bool {
	switch t {
	case PageData, PageIndex, PageTextMix, PageTextTree, PageGAM, PageSGAM,
		PageIAM, PagePFS, PageBoot, PageFileHeader, PageDiffMap, PageMLMap:
		return true
	}
	return false
}

// looksLikePage reports whether b plausibly starts a page of file 1.
func looksLikePage(b []byte) bool {
	return len(b) >= PageSize && b[0] == 1 && knownPageType(b[1]) &&
		binary.LittleEndian.Uint16(b[36:]) == 1
}

// repairTornBits undoes torn-page detection. When it is on, SQL Server
// overwrites the low two bits of the last byte of sectors 1-15 (512 bytes
// each) with a marker. m_tornBits holds the marker in its low two bits and
// sector k's original bits at bits 2k and 2k+1. Sector 0 is left alone.
func repairTornBits(p []byte, h Header) {
	if h.FlagBits&flagTornBits == 0 {
		return
	}
	for sector := 1; sector < PageSize/512; sector++ {
		i := sector*512 + 511
		p[i] = p[i]&^3 | byte(h.TornBits>>(2*sector))&3
	}
}

// Slot returns the byte offset of record slot i, or 0 if the slot's record
// has been deleted.
func (p *Page) Slot(i int) (int, error) {
	if i < 0 || i >= int(p.SlotCount) {
		return 0, fmt.Errorf("page %d: slot %d out of range (%d slots)", p.PageID, i, p.SlotCount)
	}
	off := int(binary.LittleEndian.Uint16(p.Data[PageSize-2-2*i:]))
	if off != 0 && (off < 96 || off >= PageSize-2*int(p.SlotCount)) {
		return 0, fmt.Errorf("page %d: slot %d offset %d out of range", p.PageID, i, off)
	}
	return off, nil
}
