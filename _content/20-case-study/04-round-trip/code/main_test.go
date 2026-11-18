package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"slices"
	"testing"
)

// refCRC is the FIT CRC computed one bit at a time.
func refCRC(data []byte) uint16 {
	var crc uint16
	for _, b := range data {
		crc ^= uint16(b)
		for range 8 {
			if crc&1 != 0 {
				crc = crc>>1 ^ 0xA001
			} else {
				crc >>= 1
			}
		}
	}

	return crc
}

// fitFile wraps records in a FIT file with a 14-byte header and both CRCs.
func fitFile(records ...[]byte) []byte {
	data := slices.Concat(records...)
	b := []byte{14, 0x20, 0x56, 0x08, 0, 0, 0, 0, '.', 'F', 'I', 'T'}
	binary.LittleEndian.PutUint32(b[4:8], uint32(len(data)))
	b = binary.LittleEndian.AppendUint16(b, refCRC(b))
	b = append(b, data...)

	return binary.LittleEndian.AppendUint16(b, refCRC(b))
}

// Records used by the tests.
var (
	// local 0, little-endian, global 0x0102, fields 0 (1 byte) and 1 (2 bytes)
	defLE  = []byte{0x40, 0, 0, 0x02, 0x01, 2, 0, 1, 0x00, 1, 2, 0x84}
	dataLE = []byte{0x00, 7, 0x34, 0x12}
	// local 3, big-endian, global 0x0102, field 9 (4 bytes)
	defBE  = []byte{0x43, 0, 1, 0x01, 0x02, 1, 9, 4, 0x86}
	dataBE = []byte{0x03, 0xDE, 0xAD, 0xBE, 0xEF}
	// local 15, big-endian, global 0xFF00 (not in any profile), field 253
	// before field 0, and field 250 with base type 0x55 (not a FIT base type)
	defOdd  = []byte{0x4F, 0, 1, 0xFF, 0x00, 3, 253, 4, 0x86, 0, 1, 0x00, 250, 3, 0x55}
	dataOdd = []byte{0x0F, 1, 2, 3, 4, 5, 6, 7, 8}
	// local 0 again, with a different layout: one 5-byte string field
	defRe  = []byte{0x40, 0, 0, 20, 0, 1, 3, 5, 0x07}
	dataRe = []byte{0x00, 'a', 'b', 'c', 0, 0}
)

// firstDiff describes where a and b first differ.
func firstDiff(a, b []byte) string {
	for i := range min(len(a), len(b)) {
		if a[i] != b[i] {
			return fmt.Sprintf("first difference at byte %d: got %02x, want %02x", i, a[i], b[i])
		}
	}

	return fmt.Sprintf("got %d bytes, want %d", len(a), len(b))
}

func TestRoundTrip(t *testing.T) {
	tests := []struct {
		name string
		in   []byte
	}{
		{name: "no records", in: fitFile()},
		{name: "little-endian definition and data", in: fitFile(defLE, dataLE)},
		{name: "big-endian definition and data", in: fitFile(defBE, dataBE)},
		{name: "unknown message, field order and base type", in: fitFile(defOdd, dataOdd, dataOdd)},
		{name: "interleaved local messages", in: fitFile(defLE, defBE, dataBE, dataLE, defOdd, dataBE, dataOdd)},
		{name: "local 0 redefined", in: fitFile(defLE, dataLE, defRe, dataRe, dataRe)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, err := Decode(tt.in)
			if err != nil {
				t.Fatalf("Decode of the test input: %v", err)
			}

			if got := f.Encode(); !bytes.Equal(got, tt.in) {
				t.Errorf("Encode(Decode(in)) differs from in; %s\ngot  % x\nwant % x", firstDiff(got, tt.in), got, tt.in)
			}
		})
	}
}

func TestEncodeNormalizesHeader(t *testing.T) {
	in := fitFile(defLE, dataLE, defBE, dataBE)
	body := in[14 : len(in)-2]

	// The same file with a 12-byte header and no file CRC.
	short := slices.Concat(in[:12], body)
	short[0] = 12

	f, err := Decode(short)
	if err != nil {
		t.Fatalf("Decode of the test input: %v", err)
	}

	out := f.Encode()
	if len(out) != 14+len(body)+2 {
		t.Fatalf("Encode returned %d bytes; want a 14-byte header, %d bytes of records and a 2-byte CRC", len(out), len(body))
	}

	if out[0] != 14 || !bytes.Equal(out[1:12], in[1:12]) {
		t.Errorf("header bytes 0-11 = % x; want % x (size 14, versions, data size, .FIT)", out[:12], in[:12])
	}

	if got, want := binary.LittleEndian.Uint16(out[12:14]), refCRC(out[:12]); got != want {
		t.Errorf("header CRC = %#04x; want %#04x, the CRC of bytes 0-11", got, want)
	}

	if !bytes.Equal(out[14:len(out)-2], body) {
		t.Errorf("records differ from the input; %s", firstDiff(out[14:len(out)-2], body))
	}

	if got, want := binary.LittleEndian.Uint16(out[len(out)-2:]), refCRC(out[:len(out)-2]); got != want {
		t.Errorf("file CRC = %#04x; want %#04x, the CRC of everything before it", got, want)
	}
}

func TestEditChangesOnlyThatField(t *testing.T) {
	in := fitFile(defOdd, dataOdd, defLE, dataLE)

	f, err := Decode(in)
	if err != nil {
		t.Fatalf("Decode of the test input: %v", err)
	}

	fld, ok := f.Records[3].Msg.Field(1)
	if !ok {
		t.Fatal("the test input has no field 1 in record 3")
	}

	binary.LittleEndian.PutUint16(fld.Raw, 0xBEEF)
	out := f.Encode()

	if len(out) != len(in) {
		t.Fatalf("Encode returned %d bytes; want %d", len(out), len(in))
	}

	// Field 1 of the last data record sits 2 bytes after its header byte,
	// which is the 4th byte from the end of the records.
	fieldAt := len(in) - 2 - len(dataLE) + 2

	for i := range len(in) - 2 {
		changed := in[i] != out[i]
		inField := i == fieldAt || i == fieldAt+1

		if changed && !inField {
			t.Errorf("byte %d changed from %02x to %02x; only bytes %d-%d (the edited field) and the file CRC should change",
				i, in[i], out[i], fieldAt, fieldAt+1)
		}

		if !changed && inField {
			t.Errorf("byte %d is still %02x; the edited field should be written as it is in Raw", i, in[i])
		}
	}
}
