garminctl edits FIT files that it only partly understands. The public FIT profile names many messages and fields, but a watch also writes messages and fields that no public document describes. A tool that decodes only what it knows and writes only that back would silently delete the rest.

So the decoder from the previous lesson keeps every field as raw bytes, known or not, and keeps the records in file order. Writing the file back is then mechanical: each record is written exactly as it was read, and only the bytes that the program changed on purpose differ. garminctl's project rules say it directly: preserve unknown fields and record order when editing binary formats, and keep the round-trip tests passing.

A round-trip test is the check for this: decode a file, encode it again and compare the bytes. garminctl runs it over sample files; the tests here use small files built by hand.

## What Encode writes

1. The records, in order:
   - a definition: header byte `0x40 | local`, a reserved byte `0`, the architecture byte (`0` little-endian, `1` big-endian), the global message number in that byte order, the field count, then number, size and base type for each field;
   - a data record: header byte `local`, then each field's `Raw` bytes in order.
2. A 14-byte header in front: size `14`, protocol version, profile version, the length of the records as a little-endian `uint32`, `.FIT`, then the CRC of those 12 bytes.
3. The CRC of everything before it, at the end.

Encode always writes a 14-byte header with both CRCs, so a file that came in with a 12-byte header or without CRCs comes out normalized. A definition's reserved byte is always written as 0 and its architecture byte as 0 or 1. Every other byte stays the same.

## Appending

The `Append` functions of `encoding/binary` fit this kind of code. `binary.LittleEndian.AppendUint16(b, v)` appends two bytes and returns the extended slice, like the built-in `append`. `binary.AppendByteOrder` is the interface behind them, so a definition can pick its byte order once:

```go
var order binary.AppendByteOrder = binary.LittleEndian
if d.BigEndian {
	order = binary.BigEndian
}

dst = order.AppendUint16(dst, d.GlobalNum)
```

An edit must keep each field's width: `Raw` stays as long as `Def.Size`, or the data records stop matching their definition.

## Not even this for settings

For the watch's settings garminctl goes one step further and does not write `Settings.fit` back at all. It builds a new, small settings-change file (FIT file type 41) that lists only the changed values and puts it into `GARMIN/NewFiles`; the watch applies it after the USB session ends. The builder uses the same `Encode`. The links below show it.

## Your task

Write `Encode`, `appendDefinition` and `appendData`, near the end of the file. The rest is given: the decoder from the previous lesson, which now also checks the CRCs and returns the decoded file together with a CRC error, the CRC function and `Message.Field`. When the tests pass, the program decodes a sample file, changes one field and prints the bytes that changed: the field and the file CRC.
