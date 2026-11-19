package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
)

// A temperature log file has this layout. All numbers are little-endian.
//
//	offset  size  field
//	0       4     magic "TLOG"
//	4       2     version, uint16, always 1
//	6       2     count, uint16: the number of records
//	8       8*n   count records, 8 bytes each (see Record)
//	8+8*n   4     CRC-32 (IEEE) of every byte before it, uint32
const (
	magic       = "TLOG"
	version     = 1
	headerSize  = 8
	recordSize  = 8
	trailerSize = 4
)

// header is the fixed start of the file. Its fields have fixed sizes, so
// binary.Read can fill it.
type header struct {
	Magic   [4]byte
	Version uint16
	Count   uint16
}

// Record is one measurement, 8 bytes in the file.
type Record struct {
	Time    uint32 // seconds since the log started
	Temp    int16  // hundredths of a degree Celsius
	Battery uint16 // millivolts
}

// Errors that Parse returns, wrapped with details.
var (
	ErrLength   = errors.New("length does not match the record count")
	ErrFormat   = errors.New("not a version 1 TLOG file")
	ErrChecksum = errors.New("checksum mismatch")
)

// Encode returns the file for records.
func Encode(records []Record) []byte {
	out := make([]byte, 0, headerSize+recordSize*len(records)+trailerSize)
	out = append(out, magic...)
	out = binary.LittleEndian.AppendUint16(out, version)
	out = binary.LittleEndian.AppendUint16(out, uint16(len(records))) // assumes at most 65535 records

	for _, r := range records {
		out = binary.LittleEndian.AppendUint32(out, r.Time)
		out = binary.LittleEndian.AppendUint16(out, uint16(r.Temp)) // the same 16 bits, as unsigned
		out = binary.LittleEndian.AppendUint16(out, r.Battery)
	}

	return binary.LittleEndian.AppendUint32(out, crc32.ChecksumIEEE(out))
}

// Parse reads a file written by Encode. It checks, in this order:
//
//  1. data holds at least a header and a checksum, else ErrLength;
//  2. the magic is "TLOG" and the version is 1, else ErrFormat;
//  3. len(data) is exactly what the record count needs, else ErrLength;
//  4. the checksum matches, else ErrChecksum.
//
// It returns nil records with every error.
func Parse(data []byte) ([]Record, error) {
	if len(data) < headerSize+trailerSize {
		return nil, fmt.Errorf("%w: %d bytes is too short for a file", ErrLength, len(data))
	}

	r := bytes.NewReader(data)

	var h header
	if err := binary.Read(r, binary.LittleEndian, &h); err != nil {
		return nil, err // cannot happen: the length was checked above
	}

	if string(h.Magic[:]) != magic || h.Version != version {
		return nil, fmt.Errorf("%w: magic %q, version %d", ErrFormat, h.Magic[:], h.Version)
	}

	want := headerSize + recordSize*int(h.Count) + trailerSize
	if len(data) != want {
		return nil, fmt.Errorf("%w: %d records need %d bytes, got %d", ErrLength, h.Count, want, len(data))
	}

	body := data[:len(data)-trailerSize]
	stored := binary.LittleEndian.Uint32(data[len(body):])

	if sum := crc32.ChecksumIEEE(body); sum != stored {
		return nil, fmt.Errorf("%w: stored %08x, computed %08x", ErrChecksum, stored, sum)
	}

	// binary.Read fills a whole slice of fixed-size structs in one call.
	records := make([]Record, h.Count)
	if err := binary.Read(r, binary.LittleEndian, records); err != nil {
		return nil, err
	}

	return records, nil
}

func main() {
	file := Encode([]Record{
		{Time: 0, Temp: 2150, Battery: 3700},
		{Time: 60, Temp: 2175, Battery: 3698},
		{Time: 120, Temp: -125, Battery: 3650},
	})
	fmt.Printf("% x\n", file)

	records, err := Parse(file)
	fmt.Println(records, err)

	file[10] ^= 0x01 // flip one bit in the first record
	records, err = Parse(file)
	fmt.Println(records, err)
}
