A Garmin watch keeps its settings, activities and workouts in FIT files, a binary format. Before garminctl trusts a FIT file, it checks the file's CRCs: 16-bit checksums that change when any bit of the covered bytes changes.

[Binary records and a checksum](#/io/binary-records) covers byte order, `encoding/binary`, checksums and the checks a parser of untrusted input makes; this lesson applies them to FIT.

A FIT file starts with a header of 12 or 14 bytes. Multi-byte header values are little-endian:

| Bytes | Meaning |
| --- | --- |
| 0 | Header size: 12 or 14. |
| 1 | Protocol version. |
| 2-3 | Profile version. |
| 4-7 | Data size: the number of bytes of records after the header. |
| 8-11 | The ASCII text `.FIT`. |
| 12-13 | Only in a 14-byte header: the CRC of bytes 0-11. garminctl skips the check when this field is 0. |

The records follow the header. The file may end there, or with two more bytes: the file CRC, which covers everything before it, header included.

## The CRC

FIT uses a 16-bit CRC that starts at 0. You can compute it one bit at a time, but garminctl does it four bits at a time with a table of 16 values. Each table entry is the change that one four-bit value causes. To feed a four-bit value `n` into `crc`:

```go
tmp := crcTable[crc&0x0F]
crc = (crc >> 4) & 0x0FFF
crc = crc ^ tmp ^ crcTable[n]
```

Each byte is two such steps: first the low four bits (`b & 0x0F`), then the high four bits (`b >> 4`). The result is the same as the bit-by-bit CRC-16 with the reflected polynomial `0xA001` and start value 0; the tests compare your function with one.

This kind of CRC has a useful property: the CRC of some bytes followed by their own CRC, stored little-endian, is 0.

## Checking a file

garminctl checks in this order:

1. The data must start with a FIT header (`IsFIT`, given).
2. Header size plus data size must not run past the end of the file.
3. A 14-byte header with a non-zero CRC field must match the CRC of bytes 0-11.
4. If two bytes follow the data, they must match the CRC of everything before them.

`encoding/binary` reads the numbers: `binary.LittleEndian.Uint32(data[4:8])` and `binary.LittleEndian.Uint16(data[12:14])`.

## Your task

1. Write `CRC` with the table step above.
2. Write `Check`. Return `ErrNotFIT`, `ErrHeaderCRC` or `ErrFileCRC` as they are, and wrap `ErrTruncated` with `%w` and the sizes involved. Return nil for a file that passes every check.

Run the program when the tests pass: it builds a small file, checks it, flips one bit and checks it again.
