package main

import (
	"encoding/binary"
	"errors"
	"testing"
)

// refCRC computes the same CRC one bit at a time: it is the CRC-16 with the
// reflected polynomial 0xA001 and start value 0.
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

func TestCRC(t *testing.T) {
	tests := []struct {
		name string
		data []byte
		want uint16
	}{
		{name: "no bytes", data: nil, want: 0x0000},
		{name: "one byte 0x01", data: []byte{0x01}, want: 0xC0C1},
		{name: "one byte 0x10", data: []byte{0x10}, want: 0xCC01},
		{name: "standard check string", data: []byte("123456789"), want: 0xBB3D},
		{name: "a 12-byte header", data: []byte{14, 0x10, 0x5D, 0x52, 0, 0, 0, 0, '.', 'F', 'I', 'T'}, want: 0x5D14},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CRC(tt.data); got != tt.want {
				t.Errorf("CRC(% x) = %#04x; want %#04x. For each byte, feed the low four bits "+
					"through the table step, then the high four bits.", tt.data, got, tt.want)
			}
		})
	}
}

func TestCRCMatchesBitwise(t *testing.T) {
	for n := range 64 {
		data := make([]byte, n)
		for i := range data {
			data[i] = byte(i*37 + n*11)
		}

		if got, want := CRC(data), refCRC(data); got != want {
			t.Fatalf("CRC of %d bytes (% x) = %#04x; the bit-by-bit CRC is %#04x", n, data, got, want)
		}
	}
}

func TestCRCOfDataAndItsCRCIsZero(t *testing.T) {
	data := []byte("any bytes at all")
	crc := CRC(data)
	withCRC := binary.LittleEndian.AppendUint16(data, crc)

	if got := CRC(withCRC); got != 0 {
		t.Errorf("CRC of data followed by its own CRC (little-endian) = %#04x; want 0", got)
	}
}

// file builds a FIT file: a header of hdrSize bytes for data, the data and,
// if withCRC, the file CRC. A 14-byte header gets its header CRC.
func file(hdrSize int, data []byte, withCRC bool) []byte {
	b := make([]byte, hdrSize, hdrSize+len(data)+2)
	b[0] = byte(hdrSize)
	b[1] = 0x10
	binary.LittleEndian.PutUint16(b[2:4], 21217)
	binary.LittleEndian.PutUint32(b[4:8], uint32(len(data)))
	copy(b[8:12], ".FIT")

	if hdrSize == 14 {
		binary.LittleEndian.PutUint16(b[12:14], refCRC(b[:12]))
	}

	b = append(b, data...)
	if withCRC {
		b = binary.LittleEndian.AppendUint16(b, refCRC(b))
	}

	return b
}

func TestCheck(t *testing.T) {
	data := []byte{0x40, 0x00, 0x00, 0x00, 0x00, 0x01, 0x00, 0x01, 0x00, 0x00, 0x04}

	tests := []struct {
		name string
		file []byte
		want error
	}{
		{name: "14-byte header with both CRCs", file: file(14, data, true)},
		{name: "12-byte header with a file CRC", file: file(12, data, true)},
		{name: "no file CRC after the data", file: file(14, data, false)},
		{name: "header CRC is 0", file: edit(file(14, data, true), func(b []byte) {
			b[12], b[13] = 0, 0
			// The file CRC covers the header too.
			binary.LittleEndian.PutUint16(b[len(b)-2:], refCRC(b[:len(b)-2]))
		})},
		{name: "header CRC is wrong", file: edit(file(14, data, true), func(b []byte) {
			b[12] ^= 0xFF
		}), want: ErrHeaderCRC},
		{name: "profile version changed after the header CRC", file: edit(file(14, data, true), func(b []byte) {
			b[2]++
		}), want: ErrHeaderCRC},
		{name: "one data bit flipped", file: edit(file(14, data, true), func(b []byte) {
			b[14+3] ^= 0x01
		}), want: ErrFileCRC},
		{name: "file CRC is wrong", file: edit(file(12, data, true), func(b []byte) {
			b[len(b)-1] ^= 0x80
		}), want: ErrFileCRC},
		{name: "data size larger than the file", file: edit(file(14, data, false), func(b []byte) {
			binary.LittleEndian.PutUint32(b[4:8], uint32(len(data)+1))
			binary.LittleEndian.PutUint16(b[12:14], refCRC(b[:12]))
		}), want: ErrTruncated},
		{name: "huge data size", file: edit(file(12, data, true), func(b []byte) {
			binary.LittleEndian.PutUint32(b[4:8], 0xFFFFFFF0)
		}), want: ErrTruncated},
		{name: "wrong magic", file: edit(file(14, data, true), func(b []byte) {
			b[9] = 'f'
		}), want: ErrNotFIT},
		{name: "13-byte header size", file: edit(file(14, data, true), func(b []byte) {
			b[0] = 13
		}), want: ErrNotFIT},
		{name: "shorter than a header", file: []byte{12, 0x10, 0, 0}, want: ErrNotFIT},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Check(tt.file)
			if tt.want == nil && err != nil {
				t.Fatalf("Check(% x) = %v; want nil", tt.file, err)
			}

			if !errors.Is(err, tt.want) {
				t.Fatalf("Check(% x) = %v; want an error that errors.Is matches with %v", tt.file, err, tt.want)
			}
		})
	}
}

// edit returns b after change has modified it in place.
func edit(b []byte, change func([]byte)) []byte {
	change(b)
	return b
}
