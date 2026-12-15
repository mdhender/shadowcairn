package mssql2000

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"slices"
)

// Backup is the set of database pages found in a backup file.
type Backup struct {
	pages      map[uint32]*Page
	allocated  map[uint32]bool // from the PFS pages
	Duplicates int             // page IDs seen more than once; the last copy wins
}

// PFS pages hold one byte per page for the pagesPerPFS pages starting at
// their own page ID (page 1 covers from page 0).
const (
	pagesPerPFS  = 8088
	pfsAllocated = 0x40
)

// Open reads a SQL Server 2000 backup file and indexes its pages.
//
// The backup is a Microsoft Tape Format stream whose payload is the database
// file's allocated pages, each starting on an 8 KB boundary relative to the
// first page (the file header page, page 0). Pages are not in page-ID order.
func Open(path string) (*Backup, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return parse(raw)
}

func parse(raw []byte) (*Backup, error) {
	start, err := findFirstPage(raw)
	if err != nil {
		return nil, err
	}
	b := &Backup{pages: make(map[uint32]*Page)}
	for off := start; off+PageSize <= len(raw); off += PageSize {
		buf := raw[off : off+PageSize]
		if !looksLikePage(buf) {
			continue
		}
		data := make([]byte, PageSize)
		copy(data, buf)
		h := parseHeader(data)
		repairTornBits(data, h)
		if _, dup := b.pages[h.PageID]; dup {
			b.Duplicates++
		}
		b.pages[h.PageID] = &Page{Header: h, Data: data}
	}
	if err := b.readPFS(); err != nil {
		return nil, err
	}
	return b, nil
}

func (b *Backup) readPFS() error {
	b.allocated = make(map[uint32]bool)
	for _, p := range b.pages {
		if p.Type != PagePFS {
			continue
		}
		off, err := p.Slot(0)
		if err != nil {
			return fmt.Errorf("PFS %w", err)
		}
		first := p.PageID
		if first == 1 {
			first = 0
		}
		body := p.Data[off+4:]
		for i := range min(pagesPerPFS, len(body)) {
			if body[i]&pfsAllocated != 0 {
				b.allocated[first+uint32(i)] = true
			}
		}
	}
	if len(b.allocated) == 0 {
		return errors.New("no PFS pages found")
	}
	return nil
}

func findFirstPage(raw []byte) (int, error) {
	for off := 0; off+PageSize <= len(raw); off += 512 {
		buf := raw[off:]
		if looksLikePage(buf) && buf[1] == PageFileHeader && parseHeader(buf).PageID == 0 {
			return off, nil
		}
	}
	return 0, errors.New("no SQL Server file header page found; not a SQL Server 2000 database backup?")
}

// Page returns the page with the given ID.
func (b *Backup) Page(id uint32) (*Page, error) {
	p, ok := b.pages[id]
	if !ok {
		return nil, fmt.Errorf("page %d is not in the backup", id)
	}
	return p, nil
}

// PageCount returns the number of pages found.
func (b *Backup) PageCount() int { return len(b.pages) }

// PagesOf returns the allocated pages of the given type that belong to an
// object, in page-ID order. Deallocated pages keep their old headers and
// contents, so they are skipped.
func (b *Backup) PagesOf(objectID int32, pageType uint8) []*Page {
	var out []*Page
	for _, p := range b.pages {
		if p.ObjectID == objectID && p.Type == pageType && b.allocated[p.PageID] {
			out = append(out, p)
		}
	}
	slices.SortFunc(out, func(x, y *Page) int { return cmp.Compare(x.PageID, y.PageID) })
	return out
}
