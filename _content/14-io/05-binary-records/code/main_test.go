package main

import (
	"encoding/binary"
	"errors"
	"hash/crc32"
	"slices"
	"testing"
)

// twoRecords is a valid file, written out byte by byte.
var twoRecords = []byte{
	'T', 'L', 'O', 'G', // magic
	0x01, 0x00, // version 1
	0x02, 0x00, // 2 records
	0x3c, 0x00, 0x00, 0x00, 0x66, 0x08, 0x74, 0x0e, // time 60, temp 2150, battery 3700
	0x78, 0x00, 0x00, 0x00, 0x83, 0xff, 0x42, 0x0e, // time 120, temp -125, battery 3650
	0xf2, 0x6d, 0xfe, 0x7a, // CRC-32 of the 24 bytes above
}

// withCRC returns body followed by its correct CRC-32, so a test can build
// a file that is wrong in some other way.
func withCRC(body ...byte) []byte {
	return binary.LittleEndian.AppendUint32(slices.Clone(body), crc32.ChecksumIEEE(body))
}

func TestParseValid(t *testing.T) {
	tests := []struct {
		name string
		data []byte
		want []Record
	}{
		{
			name: "two records",
			data: twoRecords,
			want: []Record{{Time: 60, Temp: 2150, Battery: 3700}, {Time: 120, Temp: -125, Battery: 3650}},
		},
		{
			name: "no records",
			data: withCRC('T', 'L', 'O', 'G', 1, 0, 0, 0),
			want: []Record{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.data)
			if err != nil {
				t.Fatalf("Parse(% x) returned error %v; want nil", tt.data, err)
			}

			if !slices.Equal(got, tt.want) {
				t.Errorf("Parse(% x) = %+v; want %+v", tt.data, got, tt.want)
			}
		})
	}
}

func TestParseInvalid(t *testing.T) {
	flipped := slices.Clone(twoRecords)
	flipped[12] ^= 0x01 // one bit of the first temperature

	badSum := slices.Clone(twoRecords)
	badSum[len(badSum)-1] ^= 0x80 // one bit of the stored checksum

	tests := []struct {
		name string
		data []byte
		want error
	}{
		{name: "empty input", data: nil, want: ErrLength},
		{name: "only a header", data: []byte{'T', 'L', 'O', 'G', 1, 0, 0, 0}, want: ErrLength},
		{name: "wrong magic", data: withCRC('T', 'L', 'O', 'X', 1, 0, 0, 0), want: ErrFormat},
		{name: "version 2", data: withCRC('T', 'L', 'O', 'G', 2, 0, 0, 0), want: ErrFormat},
		{
			name: "count says 3, file has 2 records",
			data: withCRC(append([]byte{'T', 'L', 'O', 'G', 1, 0, 3, 0}, twoRecords[8:24]...)...),
			want: ErrLength,
		},
		{
			name: "count says 1, file has 2 records",
			data: withCRC(append([]byte{'T', 'L', 'O', 'G', 1, 0, 1, 0}, twoRecords[8:24]...)...),
			want: ErrLength,
		},
		{name: "a record bit flipped", data: flipped, want: ErrChecksum},
		{name: "a checksum bit flipped", data: badSum, want: ErrChecksum},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.data)
			if !errors.Is(err, tt.want) {
				t.Errorf("Parse(% x) returned error %v; want an error that wraps %q. "+
					"Check the steps in the order the doc comment of Parse lists them.", tt.data, err, tt.want)
			}

			if got != nil {
				t.Errorf("Parse(% x) returned records %+v with an error; want nil records", tt.data, got)
			}
		})
	}
}
