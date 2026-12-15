package mssql2000

import (
	"encoding/binary"
	"os"
	"testing"
	"time"
)

func TestRepairTornBits(t *testing.T) {
	page := make([]byte, PageSize)
	const marker = 0b01
	var torn uint32 = marker
	for sector := 1; sector < 16; sector++ {
		orig := byte(sector % 4)
		page[sector*512+511] = 0xF0 | marker
		torn |= uint32(orig) << (2 * sector)
	}
	page[511] = 0xF2 // sector 0 is never overwritten
	repairTornBits(page, Header{FlagBits: flagTornBits, TornBits: torn})
	if page[511] != 0xF2 {
		t.Errorf("sector 0 changed to %#x", page[511])
	}
	for sector := 1; sector < 16; sector++ {
		if got, want := page[sector*512+511], 0xF0|byte(sector%4); got != want {
			t.Errorf("sector %d: got %#x, want %#x", sector, got, want)
		}
	}
}

func TestParseRecord(t *testing.T) {
	// status 0x30 (null bitmap + variable columns), fixed data ends at 8:
	// one int (42), 3 columns, null bitmap 0b100 (column 3 NULL), two
	// variable columns "ab" and "" ending at offsets 19 and 19.
	rec := []byte{0x30, 0, 8, 0, 42, 0, 0, 0, 3, 0, 0b100, 2, 0, 19, 0, 19, 0, 'a', 'b'}
	page := append(make([]byte, 100), rec...)
	r, err := ParseRecord(page, 100)
	if err != nil {
		t.Fatal(err)
	}
	b, err := r.Fixed(4, 4)
	if err != nil || binary.LittleEndian.Uint32(b) != 42 {
		t.Errorf("Fixed(4,4) = %v, %v; want 42", b, err)
	}
	if string(r.Var(0)) != "ab" || len(r.Var(1)) != 0 || r.Var(2) != nil {
		t.Errorf("var columns = %q %q %q", r.Var(0), r.Var(1), r.Var(2))
	}
	if r.IsNull(0) || !r.IsNull(2) || !r.IsNull(3) {
		t.Errorf("IsNull = %v %v %v, want false true true (column 4 is beyond the record)", r.IsNull(0), r.IsNull(2), r.IsNull(3))
	}
}

func TestDecodeValues(t *testing.T) {
	cases := []struct {
		name string
		col  Column
		data []byte
		want any
	}{
		{"datetime", Column{XType: xtDateTime, Length: 8}, []byte{0xb7, 0x80, 0x18, 0, 0x86, 0x8f, 0, 0},
			time.Date(2000, 8, 6, 1, 29, 12, 716666666, time.UTC)}, // 1605815 ticks of 1/300 s
		{"smalldatetime", Column{XType: xtSmallDateTime, Length: 4}, []byte{60, 0, 1, 0},
			time.Date(1900, 1, 2, 1, 0, 0, 0, time.UTC)},
		{"money", Column{XType: xtMoney, Length: 8}, []byte{0, 0, 0, 0, 0x39, 0x30, 0, 0}, Money(12345)},
		{"negative money", Column{XType: xtMoney, Length: 8}, []byte{0xff, 0xff, 0xff, 0xff, 0xc7, 0xcf, 0xff, 0xff}, Money(-12345)},
		{"decimal", Column{XType: xtDecimal, Length: 5, Scale: 2}, []byte{0, 0x39, 0x30, 0, 0}, "-123.45"},
		{"small decimal", Column{XType: xtNumeric, Length: 5, Scale: 3}, []byte{1, 5, 0, 0, 0}, "0.005"},
		{"real", Column{XType: xtReal, Length: 4}, []byte{0xcd, 0xcc, 0xcc, 0x3d}, 0.1},
		{"bit", Column{XType: xtBit, Length: 1, BitPos: 2}, []byte{0b100}, true},
		{"cp1252", Column{XType: xtChar, Length: 4}, []byte{'G', 0xe4, 0x80, 0x93}, "Gä€“"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tc.col.XOffset = 4
			rec := &Record{raw: append([]byte{0, 0, 0, 0}, tc.data...), fixedEnd: 4 + len(tc.data)}
			got, err := decodeValue(rec, tc.col)
			if err != nil {
				t.Fatal(err)
			}
			if gt, ok := got.(time.Time); ok {
				if !gt.Equal(tc.want.(time.Time)) {
					t.Errorf("got %v, want %v", gt, tc.want)
				}
				return
			}
			if got != tc.want {
				t.Errorf("got %#v, want %#v", got, tc.want)
			}
		})
	}
	if got := Money(-12345).String(); got != "-1.2345" {
		t.Errorf("Money.String() = %q", got)
	}
}

func TestDecodeKeys(t *testing.T) {
	colByID := map[int]string{1: "id", 2: "name", 3: "code"}

	// Two 32-byte key entries (colid 2 and colid 3) plus a bookmark entry (entry[30] == 1) and a heap RID (colid 0).
	keys := make([]byte, 4*sysIndexKeyEntrySize)
	binary.LittleEndian.PutUint16(keys[0*sysIndexKeyEntrySize+16:], 2)
	binary.LittleEndian.PutUint16(keys[1*sysIndexKeyEntrySize+16:], 3)
	binary.LittleEndian.PutUint16(keys[2*sysIndexKeyEntrySize+16:], 1)
	keys[2*sysIndexKeyEntrySize+30] = 1                                // clustered bookmark
	binary.LittleEndian.PutUint16(keys[3*sysIndexKeyEntrySize+16:], 0) // heap RID

	got := decodeIndexKeys(keys, colByID)
	if len(got) != 2 || got[0] != "name" || got[1] != "code" {
		t.Errorf("decodeIndexKeys = %v, want [name code]", got)
	}

	rawRef := []byte{2, 0, 3, 0}
	gotRef := decodeRefKeys(rawRef, 2, colByID)
	if len(gotRef) != 2 || gotRef[0] != "name" || gotRef[1] != "code" {
		t.Errorf("decodeRefKeys = %v, want [name code]", gotRef)
	}
}

func TestReadLOBSmallRoot(t *testing.T) {
	// Build a minimal TextMix page containing an 84-byte SMALL_ROOT record
	// (20-byte header + 28-byte payload, matching SQL Server 2000 layout).
	payload := []byte("used for Set_Group_Parameter")
	rec := make([]byte, 84)
	rec[0] = byte(RecordBlobFragment) << 1
	binary.LittleEndian.PutUint16(rec[2:], 84) // record length
	binary.LittleEndian.PutUint16(rec[12:], blobSmallRoot)
	binary.LittleEndian.PutUint16(rec[14:], uint16(len(payload)))
	// rec[16:20] are 4 zero bytes of small-root header padding.
	copy(rec[20:], payload)

	page := make([]byte, PageSize)
	const off = 96
	copy(page[off:], rec)
	// Slot 0 offset is stored in the last 2 bytes of the page.
	binary.LittleEndian.PutUint16(page[PageSize-2:], off)

	b := &Backup{
		pages: map[uint32]*Page{
			42: {
				Header: Header{PageID: 42, Type: PageTextMix, SlotCount: 1},
				Data:   page,
			},
		},
	}

	got, err := b.ReadLOB(TextPointer{Page: 42, Slot: 0})
	if err != nil {
		t.Fatalf("ReadLOB: %v", err)
	}
	if string(got) != string(payload) {
		t.Fatalf("ReadLOB = %q, want %q", got, payload)
	}
}

// TestBackup reads a real backup when MSSQL2000_BAK names one.
func TestBackup(t *testing.T) {
	path := os.Getenv("MSSQL2000_BAK")
	if path == "" {
		t.Skip("set MSSQL2000_BAK to a SQL Server 2000 backup file to run")
	}
	b, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	cat, err := b.LoadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	var rows, checked int
	for _, tbl := range cat.Tables {
		if tbl.XType != "U" {
			continue
		}
		for _, err := range b.Rows(tbl) {
			if err != nil {
				t.Fatal(err)
			}
			rows++
		}
		// A variable-length column the null bitmap marks NULL stores no
		// bytes. This holds only if the bitmap is indexed by colid - 1.
		stored := tbl.Stored()
		for _, p := range b.PagesOf(tbl.ID, PageData) {
			for slot := range int(p.SlotCount) {
				off, err := p.Slot(slot)
				if err != nil || off == 0 || RecordKind(p.Data[off]) != RecordPrimary {
					continue
				}
				rec, err := ParseRecord(p.Data, off)
				if err != nil {
					t.Fatal(err)
				}
				for _, c := range stored {
					if !c.Nullable || c.XOffset >= 0 {
						continue
					}
					checked++
					if rec.IsNull(c.ColID-1) && len(rec.Var(-c.XOffset-1)) > 0 {
						t.Fatalf("%s.%s page %d slot %d: NULL in bitmap but %d bytes stored", tbl.Name, c.Name, p.PageID, slot, len(rec.Var(-c.XOffset-1)))
					}
				}
			}
		}
	}
	t.Logf("%d tables, %d rows, %d nullable variable-length values checked", len(cat.Tables), rows, checked)
}
