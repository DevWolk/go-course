After the header, a FIT file is a stream of records. There are two kinds:

- A **definition record** describes a layout: which message it is, in which byte order its numbers are stored, and which fields it has, with their sizes.
- A **data record** holds values laid out as a definition describes, back to back, with no field numbers or separators.

A data record does not name its definition. Instead, both carry a **local message number** from 0 to 15. A data record uses the most recent definition with the same local number. A writer can define local 0 as one message, write some data, then define local 0 again with another layout.

## Record header

Every record starts with one header byte:

| Bits | Meaning |
| --- | --- |
| 7 | 1: a compressed timestamp header, a short form of data record. |
| 6 | 1: a definition record; 0: a data record. |
| 5 | In a definition: 1 when developer fields follow the normal fields. |
| 0-3 | The local message number. |

garminctl decodes compressed timestamp headers and developer fields. To keep the exercise small, your decoder rejects both with an error that wraps `errors.ErrUnsupported`.

## Definition record

After the header byte:

| Bytes | Meaning |
| --- | --- |
| 0 | Reserved. |
| 1 | Architecture: 0 for little-endian, 1 for big-endian. garminctl reads any value but 1 as little-endian. |
| 2-3 | Global message number, in that byte order. |
| 4 | Number of fields, n. |
| 5 ... | n times three bytes: field number, size in bytes, base type. |

The global message number says what the message is, for example 0 is `file_id`. The base type says how to read a field, for example `0x84` is `uint16`; this lesson keeps it as a number.

The architecture byte is where `binary.ByteOrder` helps. `binary.LittleEndian` and `binary.BigEndian` both implement that interface, so you choose one and read through it:

```go
var order binary.ByteOrder = binary.LittleEndian
if bigEndian {
	order = binary.BigEndian
}

global := order.Uint16(b[2:4])
```

The header itself is always little-endian. Add `"encoding/binary"` to the imports.

## Data record

After the header byte come the field values in the order of the definition's fields. The record's length is the sum of the field sizes (`DataSize`). `decodeData` is written for you. It copies each value into its own slice, so the decoded file does not share memory with the input.

## Untrusted input

Every count and size in the file comes from the file. Before each slice expression, check that the bytes are there and return an error that wraps `ErrTruncated` if they are not. Otherwise a damaged file panics your program with an index out of range.

## Your task

Write `Decode` and `decodeDefinition`:

1. Check the header as in the previous lesson and keep the protocol and profile versions. Skip CRC checks here.
2. Read records from the end of the header to header size + data size; ignore anything after that (the file CRC).
3. For each record append a `Record` with either `Def` or `Msg` set, in file order. A data record's `Msg.Def` must be the `*Definition` from its definition record.
4. Return `ErrUndefined` (wrapped or not) for a data record whose local number has no definition yet.

Wrap errors with the record's position, such as `record at byte 26: truncated: ...`, so that a reader can find the bad spot. The program prints the records of a small sample file.
