# bakdump

`bakdump` reads a Microsoft SQL Server 2000 full database backup (`.BAK`) and
prints its schema and rows, or exports every user table to SQLite. It needs no
SQL Server instance and runs anywhere Go does.

It exists to recover Mysticora's game database (`Myr_NM_orig`, SQL Server
2000) from the backups in Channing's material. The reader is the package
`app/legacy/mssql2000`; the command is `legacy/bakdump`.

## Usage

```sh
go run ./legacy/bakdump COMMAND FILE.BAK [ARGS]
```

| Command | Arguments | Output |
|---|---|---|
| `schema` | | Every table and its columns: name, type, length, nullability, storage offset. |
| `counts` | | Row count and decode-error count for each user table. |
| `check` | | User tables whose row count differs from `sysindexes.rowcnt`, or whose first column has duplicate values. |
| `rows` | `TABLE [N]` | The first `N` rows (default 10) of `TABLE`, one JSON object per line. Table names are case-insensitive. |
| `export` | `OUT.sqlite` | A new SQLite database holding every user table. Refuses to overwrite an existing file. |

The `check` output needs judgment. SQL Server 2000 does not keep
`sysindexes.rowcnt` up to date, so a higher count from the backup is normal;
a *lower* count would mean missing data. And a table's first column is often
only part of its key, so duplicates there are not necessarily errors.

## Exporting the Mysticora game database

The newest game backup is from May 2008, zipped on the old website:

```sh
unzip channing/mysticora.com/mysticora.com/downloads/Myr_NM_orig_db.zip -d /tmp/myr
go run ./legacy/bakdump export /tmp/myr/Myr_NM_orig_db_200805110200.BAK data/myr_nm_2008.sqlite
```

This writes 334 tables and 780,938 rows (47 MB) in about two seconds.
`mysproj/Myr_NM1.BAK` and `mysproj/Myr_NM_orig.BAK` are older (2004) copies of
the same database and should export the same way.

`channing/`, `archives/` and `data/` are ignored by Git. Keep exports in
`data/`: they come from Channing's material and must not be committed.

## Export format

Each user table becomes a SQLite table with the same name and columns, in
`colid` order. Computed columns are skipped. `NOT NULL` is kept; primary
keys, indexes, and foreign keys are recorded in `legacy_indexes` and
`legacy_foreign_keys`.

| SQL Server type | SQLite | Value |
|---|---|---|
| `tinyint`, `smallint`, `int`, `bigint` | `INTEGER` | |
| `bit` | `INTEGER` | 0 or 1 |
| `real`, `float` | `REAL` | `real` is rounded to its shortest decimal form (0.1, not 0.10000000149) |
| `char`, `varchar`, `text` | `TEXT` | Decoded from Windows-1252 |
| `nchar`, `nvarchar`, `ntext` | `TEXT` | Decoded from UTF-16 |
| `datetime`, `smalldatetime` | `TEXT` | ISO 8601, `2006-01-02T15:04:05.000` |
| `decimal`, `numeric`, `money`, `smallmoney` | `TEXT` | Exact decimal |
| `binary`, `varbinary`, `image`, `timestamp` | `BLOB` | |
| `uniqueidentifier` | `TEXT` | |

The `legacy_columns` table records each exported column's original type:

| Column | Meaning |
|---|---|
| `table_name`, `column_name` | Where the column is |
| `colid` | Its position in SQL Server |
| `sql_type`, `length`, `prec`, `scale` | Its SQL Server type |
| `nullable` | 1 if it allows NULL |

## How the reader works

These details were worked out from the Mysticora backups. They are what a
future change is most likely to break.

- **Pages.** After the Microsoft Tape Format headers, the backup holds the
  database's allocated 8 KB pages, each on an 8 KB boundary measured from the
  file header page (page 0). They are not in page order, so the reader indexes
  them by the page ID in each header.
- **Torn-page detection.** The database had it on. SQL Server overwrites the
  low two bits of the last byte of sectors 1–15 (512 bytes each) with a
  marker, and keeps the originals in the header's `m_tornBits`: the marker in
  bits 0–1, sector *k* in bits 2*k* and 2*k*+1. Sector 0 is untouched. The
  reader restores the bits before anything else reads the page.
- **Allocation.** Deallocated pages keep their old headers and rows. The
  reader uses only pages that a PFS page marks allocated (bit `0x40`); without
  this, `tkey_title` gains 593 rows that had been deleted.
- **Catalog.** The reader hard-codes just enough of `syscolumns` (object 3) to
  read the rows that describe `syscolumns` itself, then reads `syscolumns` and
  `sysobjects` (object 1) with the layouts they record. A column is nullable
  when bit `0x01` of `typestat` is clear. A computed column has bit `0x04` of
  `colstat` set.
- **Rows.** Records are in the FixedVar format: fixed columns at
  `syscolumns.xoffset` from the record start, variable columns by index
  (`xoffset` −1, −2, …). The null bitmap is indexed by `colid − 1`. Forwarding
  stubs and ghost records are skipped; forwarded rows are read where they live.
- **Text and image.** A `text`, `ntext` or `image` column holds a 16-byte
  pointer to a fragment on a text page. A small root (type 0) holds the data
  itself. A large root (type 4) links to data fragments (type 3), with a
  running byte total per link. Type 8 is an empty value.

## Limitations

- SQL Server 2000 only (page header version 1), single-file databases, full
  backups. Transaction-log records in the backup are ignored.
- Text roots above level 0 (values over roughly 40 KB) are reported as errors.
  None occur in the Mysticora backups.
- Rows come from data pages, not indexes, so tables come out in page order,
  not key order.
- `sql_variant` values are exported as raw bytes.

## Tests

```sh
go test ./legacy/...                                     # unit tests
MSSQL2000_BAK=/path/to/backup.BAK go test ./legacy/...   # also read a real backup
```

The real-backup test decodes every row of every user table. It also checks
that every variable-length value the null bitmap marks NULL is stored empty,
which confirms the bitmap indexing.
