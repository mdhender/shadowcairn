package mssql2000

import (
	"cmp"
	"fmt"
	"iter"
	"slices"
	"strings"
)

// Fixed object IDs of the SQL Server 2000 system tables we read.
const (
	objSysObjects = 1
	objSysIndexes = 2
	objSysColumns = 3
)

// Column describes one column, as recorded in syscolumns.
type Column struct {
	Name     string
	ColID    int
	XType    uint8
	Length   int
	Prec     int
	Scale    int
	XOffset  int // >0: byte offset in the record; <0: -(variable column index + 1)
	BitPos   int
	Computed bool
	Nullable bool
}

// TypeName returns the SQL Server name of the column's type.
func (c Column) TypeName() string {
	if n, ok := typeNames[c.XType]; ok {
		return n
	}
	return fmt.Sprintf("xtype%d", c.XType)
}

// Table is a table (or other object with columns) from sysobjects.
type Table struct {
	ID          int32
	Name        string
	XType       string // "U" user table, "S" system table, "V" view, ...
	Columns     []Column
	Indexes     []Index
	ForeignKeys []ForeignKey
}

// Stored returns the columns that are physically stored in each row.
func (t *Table) Stored() []Column {
	return slices.DeleteFunc(slices.Clone(t.Columns), func(c Column) bool { return c.Computed })
}

// Catalog is the database's schema.
type Catalog struct {
	Tables []*Table // sorted by name
	byID   map[int32]*Table
}

// Table returns the table with the given name, case-insensitively.
func (c *Catalog) Table(name string) (*Table, bool) {
	for _, t := range c.Tables {
		if strings.EqualFold(t.Name, name) {
			return t, true
		}
	}
	return nil, false
}

// bootstrapSysColumns is just enough of syscolumns' layout to read the rows
// that describe syscolumns itself; everything else comes from those rows.
var bootstrapSysColumns = &Table{ID: objSysColumns, Name: "syscolumns", Columns: []Column{
	{Name: "name", ColID: 1, XType: xtNVarChar, Length: 256, XOffset: -1},
	{Name: "id", ColID: 2, XType: xtInt, Length: 4, XOffset: 4},
	{Name: "xtype", ColID: 3, XType: xtTinyInt, Length: 1, XOffset: 8},
	{Name: "length", ColID: 6, XType: xtSmallInt, Length: 2, XOffset: 12},
	{Name: "xprec", ColID: 7, XType: xtTinyInt, Length: 1, XOffset: 14},
	{Name: "xscale", ColID: 8, XType: xtTinyInt, Length: 1, XOffset: 15},
	{Name: "colid", ColID: 9, XType: xtSmallInt, Length: 2, XOffset: 16},
	{Name: "xoffset", ColID: 10, XType: xtSmallInt, Length: 2, XOffset: 18},
	{Name: "bitpos", ColID: 11, XType: xtTinyInt, Length: 1, XOffset: 20},
	{Name: "colstat", ColID: 13, XType: xtSmallInt, Length: 2, XOffset: 22},
}}

const (
	colstatComputed = 0x0004
	typestatNotNull = 0x01
)

// LoadCatalog reads sysobjects and syscolumns.
func (b *Backup) LoadCatalog() (*Catalog, error) {
	all, err := b.readColumns(bootstrapSysColumns)
	if err != nil {
		return nil, fmt.Errorf("reading syscolumns with bootstrap layout: %w", err)
	}
	sysColumns := &Table{ID: objSysColumns, Name: "syscolumns", XType: "S", Columns: all[objSysColumns]}
	if len(sysColumns.Columns) == 0 {
		return nil, fmt.Errorf("syscolumns does not describe itself")
	}
	// Re-read with the real layout to pick up nullability from typestat.
	if all, err = b.readColumns(sysColumns); err != nil {
		return nil, fmt.Errorf("reading syscolumns: %w", err)
	}

	sysObjects := &Table{ID: objSysObjects, Name: "sysobjects", XType: "S", Columns: all[objSysObjects]}
	cat := &Catalog{byID: make(map[int32]*Table)}
	objNames := make(map[int32]string)
	for row, err := range b.Rows(sysObjects) {
		if err != nil {
			return nil, fmt.Errorf("reading sysobjects: %w", err)
		}
		id, _ := row["id"].(int64)
		name, _ := row["name"].(string)
		xtype, _ := row["xtype"].(string)
		objNames[int32(id)] = name
		cols := all[int32(id)]
		if len(cols) == 0 {
			continue
		}
		t := &Table{ID: int32(id), Name: name, XType: strings.TrimSpace(xtype), Columns: cols}
		cat.Tables = append(cat.Tables, t)
		cat.byID[t.ID] = t
	}
	slices.SortFunc(cat.Tables, func(x, y *Table) int { return cmp.Compare(x.Name, y.Name) })
	if err := b.loadKeys(cat, objNames); err != nil {
		return nil, err
	}
	return cat, nil
}

// readColumns reads every syscolumns row using the given layout, grouped by
// object ID and sorted by colid.
func (b *Backup) readColumns(layout *Table) (map[int32][]Column, error) {
	out := make(map[int32][]Column)
	for row, err := range b.Rows(layout) {
		if err != nil {
			return nil, err
		}
		num := func(k string) int { v, _ := row[k].(int64); return int(v) }
		c := Column{
			Name:     fmt.Sprint(row["name"]),
			ColID:    num("colid"),
			XType:    uint8(num("xtype")),
			Length:   num("length"),
			Prec:     num("xprec"),
			Scale:    num("xscale"),
			XOffset:  num("xoffset"),
			BitPos:   num("bitpos"),
			Computed: num("colstat")&colstatComputed != 0,
		}
		if _, ok := row["typestat"]; ok {
			c.Nullable = num("typestat")&typestatNotNull == 0
		}
		id := int32(num("id"))
		out[id] = append(out[id], c)
	}
	for _, cols := range out {
		slices.SortFunc(cols, func(x, y Column) int { return cmp.Compare(x.ColID, y.ColID) })
	}
	return out, nil
}

// Rows yields each live row of a table as a map from column name to value.
// It reads every data page whose header names the table, so it relies on the
// backup containing only allocated pages.
func (b *Backup) Rows(t *Table) iter.Seq2[map[string]any, error] {
	return func(yield func(map[string]any, error) bool) {
		stored := t.Stored()
		for _, p := range b.PagesOf(t.ID, PageData) {
			for slot := range int(p.SlotCount) {
				off, err := p.Slot(slot)
				if err != nil {
					if !yield(nil, err) {
						return
					}
					continue
				}
				if off == 0 {
					continue // deleted slot
				}
				if k := RecordKind(p.Data[off]); k != RecordPrimary && k != RecordForwarded {
					continue // stubs and ghosts; forwarded rows are read where they live
				}
				rec, err := ParseRecord(p.Data, off)
				var row map[string]any
				if err == nil {
					row, err = b.decodeRow(rec, stored)
				}
				if err != nil {
					err = fmt.Errorf("%s: page %d slot %d: %w", t.Name, p.PageID, slot, err)
				}
				if !yield(row, err) {
					return
				}
			}
		}
	}
}

// decodeRow decodes a record's stored columns, following text pointers so
// that text and ntext come back as strings and image as bytes.
func (b *Backup) decodeRow(rec *Record, cols []Column) (map[string]any, error) {
	row := make(map[string]any, len(cols))
	for _, c := range cols {
		v, err := decodeValue(rec, c)
		if err != nil {
			return nil, fmt.Errorf("column %s: %w", c.Name, err)
		}
		if ptr, ok := v.(TextPointer); ok {
			data, err := b.ReadLOB(ptr)
			if err != nil {
				return nil, fmt.Errorf("column %s: %w", c.Name, err)
			}
			switch c.XType {
			case xtText:
				v = DecodeCP1252(data)
			case xtNText:
				v = decodeUTF16(data)
			default:
				v = data
			}
		}
		row[c.Name] = v
	}
	return row, nil
}
