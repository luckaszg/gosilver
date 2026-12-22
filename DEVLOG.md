# Devlog

Notes on why things changed. Newest at the top.

---

## 2026-12-04: Dropped tables, rewrote `write` around the WAL

The old model (tables inside a JSON file, see below) is gone. Removed:

- `createTable`, `GetGosilverState`, the table-aware `read`, and the commented-out table `write`
- the `.gs` JSON state file

Why: every operation read the whole JSON file, unmarshaled it, changed one thing and wrote the whole file back. That's O(size of the DB) per write and not crash-safe: die halfway through `os.WriteFile` and the state is gone. Tables were also an abstraction I didn't need yet. The core of a KV store is `key -> value`; tables/namespaces can be a key prefix later.

What's there now:

- `write(mt, value)` generates a UUIDv7 key, appends a record to `db/gs.wal`, `fsync`s, then inserts into the memtable.
- Record format:

  ```
  [op 1B][keyLen uvarint][key][valLen uvarint][value][crc32 4B LE]
  ```

  - **Lengths are stored** because on replay the reader only sees a stream of bytes. `len()` only exists at write time.
  - **uvarint for lengths**: they're usually small (a 16-byte key's length is 1 byte), and keys can be any size.
  - **CRC32 over the whole record** (op + lengths + key + value), not just the value. A flipped bit in a length would otherwise go unnoticed and misframe every record after it.
  - **CRC is fixed 4 bytes, little endian**: it uses the full 32-bit range, so a varint would usually be 5 bytes. A fixed size also makes it easy to find at the end.
- `Sync()` before `mt.Insert()`, so the memtable never has something the log doesn't.

`read` is a stub for now.

## 2026-12-03: Moved the RB tree into gorithms

The red-black tree I wrote for the memtable moved into my own algorithms package, [`gorithms`](https://github.com/luckaszg/gorithms) (`tree.RBTree`), and I deleted the local `memtable` package. A balanced tree isn't specific to a database, and keeping it separate means gosilver only deals with storage logic.

## 2026-12-01: Split into `wal` and `memtable` packages, removed `utils`

- `wal` holds the `Operation` type (`OpNone`, `OpRead`, `OpWrite`, `OpDelete`).
- `memtable` held the first RB tree draft (later moved out, see above).
- Removed `utils`: it was turning into a dump for anything shared (`JSON` type, `GetGosilverState`, the tree draft). Packages named after what they do are easier to follow.

## 2026-11-28 → 11-30: First WAL + memtable

The idea: stop rewriting a file per write. Append every change to a log (durability), keep the current data in a sorted in-memory structure (fast reads), and later flush that to SSTables. That's basically an LSM tree.

- First `writeWal(op, key, value)` just appended `op + key + value` with no lengths, so records couldn't be split apart when reading back.
- Tried separating records with newlines (`fmt.Fprintln`). Bad idea: values are binary, so a `\n` byte can show up anywhere, and `Fprintln` on a `[]byte` prints `[1 2 3 ...]` as text anyway. Reverted. Length-prefixing (12-04) is the actual fix.
- Switched value encoding from JSON to msgpack: smaller and binary. (Now `write` just takes `[]byte`, so encoding is the caller's problem.)
- Memtable picked as a red-black tree: sorted keys (needed for SSTables/range scans) with O(log n) insert/lookup.

## 2026-11-24 → 11-26: v0, JSON file with tables

First version: one `db/<name>.gs` file holding a JSON object:

```json
{ "user": { "<uuidv7>": { "name": "...", "id": "..." } } }
```

- `createTable`, `write(table, record)`, `read(table, uuid)`
- UUIDv7 as record IDs: time-ordered, so they sort roughly by insert time.
- Moved the shared state loading into `utils.GetGosilverState`.

Good enough to get something running, but every op loaded and rewrote the entire file, which led to the WAL work above.

---

## Next

- WAL replay on startup: read records, verify CRC, rebuild the memtable. Truncate at the first partial or corrupt record (torn write).
- Return errors from `write` instead of `log.Fatal`.
- Keep the WAL file open instead of reopening it on every write.
- Implement `read` against the memtable.
- (WIP) Flush the memtable to an SSTable when it passes a size threshold.
