Many file formats and network protocols are binary: a fixed header, records of fixed size, and a checksum at the end. Garmin's FIT activity files work this way. The `encoding/binary` package reads and writes the numbers in such formats.

## Byte order

A `uint32` takes four bytes, and a format has to say which comes first. Little-endian stores the lowest byte first, big-endian the highest. `binary.LittleEndian` and `binary.BigEndian` convert between numbers and bytes:

```go
le := binary.LittleEndian
n := le.Uint16(data[6:8])        // read two bytes as a uint16
le.PutUint32(buf[0:4], size)     // write into an existing slice
out = le.AppendUint16(out, 1)    // append to a slice, like append
```

`Uint16`, `Uint32` and `Uint64` panic when the slice is too short, so check the length of the data before you slice it. For signed numbers, convert: `int16(le.Uint16(b))` keeps the same 16 bits.

## Whole structs

`binary.Read(r, order, &v)` fills `v` from a Reader, and `binary.Write(w, order, v)` does the opposite. `v` must have a fixed size: types with an explicit size (`uint16`, `int32`, `float64`, `bool`, but not `int` or `string`), arrays of them, structs made only of such fields, or a slice of such values. Fields are read in declaration order with no padding between them, so the struct mirrors the layout:

```go
type header struct {
	Magic   [4]byte
	Version uint16
	Count   uint16
}

var h header
err := binary.Read(bytes.NewReader(data), binary.LittleEndian, &h)
```

`binary.Size(v)` returns the encoded size: 8 for this header. Like `io.ReadFull`, `binary.Read` returns `io.EOF` when no bytes were left and `io.ErrUnexpectedEOF` when the data ended part-way.

`binary.Read` looks at structs through reflection, and the package documentation says it favors simplicity over efficiency. Slicing the bytes and calling `Uint16` directly is the other common style; the solution of this exercise uses both.

## Checksums

A checksum detects damaged data: the writer stores a short value computed from the bytes, and the reader computes it again and compares. `hash/crc32` computes the CRC-32 used by ZIP and PNG:

```go
sum := crc32.ChecksumIEEE(data)
```

Hashes such as `crc32.NewIEEE()` and `sha256.New()` implement `hash.Hash`: an `io.Writer` whose `Write` never fails, plus a `Sum` method. With them you can compute a checksum while the data streams past, for example with `io.Copy(io.MultiWriter(dst, h), src)`, and read the result with `h.Sum32()` (CRC-32) or `h.Sum(nil)` (any hash). A CRC finds accidental damage. It does not protect against deliberate changes, because anyone can compute a new CRC; that takes cryptography, such as a signature.

FIT uses its own 16-bit CRC with a 16-entry table; [Check a FIT file's CRC](#/case-study/fit-crc) has you write it as garminctl does.

## Untrusted input

A file from disk or the network may be damaged or crafted. A parser must not panic or allocate memory because a header says so:

- check that the data is long enough before slicing it;
- check counts and sizes from the header against the real length before using them;
- verify the checksum before you trust the content;
- return an error that says what is wrong, and wrap a sentinel so callers can tell the cases apart.

## Your task

`main.go` describes a small temperature log format and has a working `Encode`. Write `Parse`, its reverse. Its doc comment lists the checks and the order in which to make them. Return `nil` records with every error, and wrap the matching sentinel with `%w` so `errors.Is` finds it.

The tests feed `Parse` byte slices written out by hand, including files with a wrong magic, a wrong record count and a flipped bit.
