package mssql2000

import (
	"cmp"
	"encoding/binary"
	"fmt"
	"slices"
	"strings"
)

// Index describes an index or primary key constraint from sysindexes.
type Index struct {
	Name       string
	IndID      int
	PrimaryKey bool
	Unique     bool
	Clustered  bool
	Columns    []string
}

// ForeignKey describes a foreign key constraint from sysreferences.
type ForeignKey struct {
	Name       string
	Columns    []string
	RefTable   string
	RefColumns []string
}

const (
	idxStatusUnique     = 0x0002
	idxStatusAutoStats  = 0x0040
	idxStatusPrimaryKey = 0x0800
	idxStatusUniqueKey  = 0x1000
	idxStatusHypothetic = 0x0020
	idxStatusStats      = 0x00800000 | 0x01000000

	sysIndexKeyEntrySize = 32
)

// loadKeys populates Indexes and ForeignKeys on every table in cat by reading
// sysindexes and sysreferences.
func (b *Backup) loadKeys(cat *Catalog, objNames map[int32]string) error {
	colByTable := make(map[int32]map[int]string, len(cat.Tables))
	for _, t := range cat.Tables {
		m := make(map[int]string, len(t.Columns))
		for _, c := range t.Columns {
			m[c.ColID] = c.Name
		}
		colByTable[t.ID] = m
	}

	if sysIdx, ok := cat.Table("sysindexes"); ok {
		for row, err := range b.Rows(sysIdx) {
			if err != nil {
				return fmt.Errorf("reading sysindexes: %w", err)
			}
			indid := int(asInt64(row["indid"]))
			if indid < 1 || indid >= 255 {
				continue // 0 is heap, 255 is text/image chain
			}
			status := asInt64(row["status"])
			name, _ := row["name"].(string)
			if status&(idxStatusAutoStats|idxStatusHypothetic|idxStatusStats) != 0 || strings.HasPrefix(name, "_WA_Sys_") {
				continue
			}
			tid := int32(asInt64(row["id"]))
			tbl, ok := cat.byID[tid]
			if !ok || tbl.XType != "U" {
				continue
			}
			keys, _ := row["keys"].([]byte)
			cols := decodeIndexKeys(keys, colByTable[tid])
			if len(cols) == 0 {
				continue
			}
			isPK := status&idxStatusPrimaryKey != 0
			isUnique := isPK || status&(idxStatusUnique|idxStatusUniqueKey) != 0
			tbl.Indexes = append(tbl.Indexes, Index{
				Name:       name,
				IndID:      indid,
				PrimaryKey: isPK,
				Unique:     isUnique,
				Clustered:  indid == 1,
				Columns:    cols,
			})
		}
		for _, t := range cat.Tables {
			slices.SortFunc(t.Indexes, func(a, b Index) int {
				if a.PrimaryKey != b.PrimaryKey {
					if a.PrimaryKey {
						return -1
					}
					return 1
				}
				return cmp.Compare(a.IndID, b.IndID)
			})
		}
	}

	if sysRef, ok := cat.Table("sysreferences"); ok {
		for row, err := range b.Rows(sysRef) {
			if err != nil {
				return fmt.Errorf("reading sysreferences: %w", err)
			}
			fkeyID := int32(asInt64(row["fkeyid"]))
			rkeyID := int32(asInt64(row["rkeyid"]))
			constID := int32(asInt64(row["constid"]))
			keycnt := int(asInt64(row["keycnt"]))
			child, okChild := cat.byID[fkeyID]
			parent, okParent := cat.byID[rkeyID]
			if !okChild || !okParent || child.XType != "U" || parent.XType != "U" {
				continue
			}
			forkeys, _ := row["forkeys"].([]byte)
			refkeys, _ := row["refkeys"].([]byte)
			cols := decodeRefKeys(forkeys, keycnt, colByTable[fkeyID])
			refCols := decodeRefKeys(refkeys, keycnt, colByTable[rkeyID])
			if len(cols) == 0 || len(cols) != len(refCols) {
				continue
			}
			child.ForeignKeys = append(child.ForeignKeys, ForeignKey{
				Name:       objNames[constID],
				Columns:    cols,
				RefTable:   parent.Name,
				RefColumns: refCols,
			})
		}
		for _, t := range cat.Tables {
			slices.SortFunc(t.ForeignKeys, func(a, b ForeignKey) int {
				return cmp.Compare(a.Name, b.Name)
			})
		}
	}
	return nil
}

// decodeIndexKeys extracts the user-defined key column names from a SQL Server
// 2000 sysindexes.keys blob (array of 32-byte key descriptors). Entries with
// colid 0 (heap RID) or byte 30 non-zero (appended clustering/bookmark key on
// non-clustered indexes) are skipped.
func decodeIndexKeys(keys []byte, colByID map[int]string) []string {
	n := len(keys) / sysIndexKeyEntrySize
	out := make([]string, 0, n)
	for i := range n {
		entry := keys[i*sysIndexKeyEntrySize : (i+1)*sysIndexKeyEntrySize]
		colid := int(binary.LittleEndian.Uint16(entry[16:18]))
		if colid == 0 || entry[30] != 0 {
			continue
		}
		if name, ok := colByID[colid]; ok {
			out = append(out, name)
		}
	}
	return out
}

// decodeRefKeys decodes a sysreferences forkeys/refkeys blob (little-endian
// uint16 colids) into column names.
func decodeRefKeys(raw []byte, keycnt int, colByID map[int]string) []string {
	out := make([]string, 0, keycnt)
	for i := range keycnt {
		if (i+1)*2 > len(raw) {
			break
		}
		colid := int(binary.LittleEndian.Uint16(raw[i*2 : (i+1)*2]))
		if name, ok := colByID[colid]; ok {
			out = append(out, name)
		}
	}
	return out
}

func asInt64(v any) int64 {
	n, _ := v.(int64)
	return n
}
