package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
)

// fitFile wraps records in a FIT header of hdrSize bytes. The CRC fields are
// left at 0; Decode does not check them.
func fitFile(hdrSize int, records ...[]byte) []byte {
	data := slices.Concat(records...)
	b := make([]byte, hdrSize, hdrSize+len(data))
	b[0] = byte(hdrSize)
	b[1] = 0x20
	binary.LittleEndian.PutUint16(b[2:4], 2134)
	binary.LittleEndian.PutUint32(b[4:8], uint32(len(data)))
	copy(b[8:12], ".FIT")

	return append(b, data...)
}

// Records used by the tests.
var (
	// local 0, little-endian, global 0x0102, fields 0 (1 byte) and 1 (2 bytes)
	defLE = []byte{0x40, 0, 0, 0x02, 0x01, 2, 0, 1, 0x00, 1, 2, 0x84}
	// local 3, big-endian, global 0x0102, field 9 (4 bytes)
	defBE = []byte{0x43, 0, 1, 0x01, 0x02, 1, 9, 4, 0x86}
	// local 0, little-endian, global 20, no fields
	defEmpty = []byte{0x40, 0, 0, 20, 0, 0}
	// data for defLE
	dataLE = []byte{0x00, 7, 0x34, 0x12}
	// data for defBE
	dataBE = []byte{0x03, 0xDE, 0xAD, 0xBE, 0xEF}
)

// describe renders the records of f as text, one line per record.
func describe(f *File) []string {
	var out []string

	for _, r := range f.Records {
		switch {
		case r.Def != nil && r.Msg == nil:
			out = append(out, fmt.Sprintf("def local=%d global=%d bigEndian=%v fields=%v",
				r.Def.LocalNum, r.Def.GlobalNum, r.Def.BigEndian, r.Def.Fields))
		case r.Msg != nil && r.Def == nil:
			s := fmt.Sprintf("data local=%d global=%d", r.Msg.Def.LocalNum, r.Msg.Def.GlobalNum)
			for _, fld := range r.Msg.Fields {
				s += fmt.Sprintf(" %d:%x", fld.Def.Num, fld.Raw)
			}

			out = append(out, s)
		default:
			out = append(out, "a Record with both or neither of Def and Msg set")
		}
	}

	return out
}

func TestDecodeHeader(t *testing.T) {
	for _, size := range []int{12, 14} {
		t.Run(fmt.Sprintf("%d-byte header", size), func(t *testing.T) {
			f, err := Decode(fitFile(size, defLE, dataLE))
			if err != nil {
				t.Fatalf("Decode: %v; want no error", err)
			}

			if f.ProtocolVersion != 0x20 || f.ProfileVersion != 2134 {
				t.Errorf("got protocol %#x, profile %d; want 0x20 and 2134 from bytes 1 and 2-3 (little-endian)",
					f.ProtocolVersion, f.ProfileVersion)
			}

			if len(f.Records) != 2 {
				t.Errorf("got %d records; want 2. Records start right after the header, at byte %d.", len(f.Records), size)
			}
		})
	}
}

func TestDecodeRecords(t *testing.T) {
	tests := []struct {
		name    string
		records [][]byte
		want    []string
	}{
		{
			name:    "little-endian definition and its data",
			records: [][]byte{defLE, dataLE},
			want: []string{
				"def local=0 global=258 bigEndian=false fields=[{0 1 0} {1 2 132}]",
				"data local=0 global=258 0:07 1:3412",
			},
		},
		{
			name:    "big-endian definition",
			records: [][]byte{defBE, dataBE},
			want: []string{
				"def local=3 global=258 bigEndian=true fields=[{9 4 134}]",
				"data local=3 global=258 9:deadbeef",
			},
		},
		{
			name:    "two local messages interleaved",
			records: [][]byte{defLE, defBE, dataBE, dataLE, dataBE},
			want: []string{
				"def local=0 global=258 bigEndian=false fields=[{0 1 0} {1 2 132}]",
				"def local=3 global=258 bigEndian=true fields=[{9 4 134}]",
				"data local=3 global=258 9:deadbeef",
				"data local=0 global=258 0:07 1:3412",
				"data local=3 global=258 9:deadbeef",
			},
		},
		{
			name:    "a new definition replaces the old one for its local number",
			records: [][]byte{defLE, dataLE, defEmpty, {0x00}},
			want: []string{
				"def local=0 global=258 bigEndian=false fields=[{0 1 0} {1 2 132}]",
				"data local=0 global=258 0:07 1:3412",
				"def local=0 global=20 bigEndian=false fields=[]",
				"data local=0 global=20",
			},
		},
		{
			name:    "no records",
			records: nil,
			want:    nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, err := Decode(fitFile(14, tt.records...))
			if err != nil {
				t.Fatalf("Decode: %v; want no error", err)
			}

			if got := describe(f); !slices.Equal(got, tt.want) {
				t.Errorf("records:\n%q\nwant:\n%q", got, tt.want)
			}
		})
	}
}

func TestDataPointsToItsDefinition(t *testing.T) {
	f, err := Decode(fitFile(14, defLE, dataLE, defBE, dataBE))
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}

	if len(f.Records) != 4 || f.Records[1].Msg == nil || f.Records[3].Msg == nil {
		t.Fatalf("got %d records; want definition, data, definition, data", len(f.Records))
	}

	if f.Records[1].Msg.Def != f.Records[0].Def || f.Records[3].Msg.Def != f.Records[2].Def {
		t.Error("a data record's Def must be the same *Definition that its definition record holds")
	}
}

func TestTrailingCRCIsNotARecord(t *testing.T) {
	data := append(fitFile(14, defLE, dataLE), 0x12, 0x34)

	f, err := Decode(data)
	if err != nil {
		t.Fatalf("Decode of a file with a file CRC: %v; want no error. "+
			"Stop reading records at header size + data size.", err)
	}

	if len(f.Records) != 2 {
		t.Errorf("got %d records; want 2", len(f.Records))
	}
}

func TestRawIsACopy(t *testing.T) {
	data := fitFile(14, defLE, dataLE)

	f, err := Decode(data)
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}

	clear(data)

	if got := describe(f); len(got) != 2 || got[1] != "data local=0 global=258 0:07 1:3412" {
		t.Errorf("after the input was zeroed the records read %q; the decoded file must not share memory with the input", got)
	}
}

func TestDecodeErrors(t *testing.T) {
	tests := []struct {
		name string
		data []byte
		want error
		pos  string // where the bad record starts; "" when the header is at fault
	}{
		{name: "not FIT", data: []byte("hello, world, hello"), want: ErrNotFIT},
		{name: "data size past the end", data: fitFile(14, defLE, dataLE)[:20], want: ErrTruncated},
		{name: "data before its definition", data: fitFile(14, dataLE), want: ErrUndefined, pos: "14"},
		{name: "data for another local number", data: fitFile(14, defLE, dataBE), want: ErrUndefined, pos: "26"},
		{name: "definition cut in its fixed part", data: fitFile(14, defLE[:4]), want: ErrTruncated, pos: "14"},
		{name: "definition cut in its field list", data: fitFile(14, defLE[:10]), want: ErrTruncated, pos: "14"},
		{name: "data record cut short", data: fitFile(14, defLE, dataLE[:3]), want: ErrTruncated, pos: "26"},
		{name: "compressed timestamp header", data: fitFile(14, defLE, []byte{0x85, 7, 0x34, 0x12}), want: errors.ErrUnsupported, pos: "26"},
		{name: "developer fields", data: fitFile(14, []byte{0x60, 0, 0, 0, 0, 0, 0}), want: errors.ErrUnsupported, pos: "14"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Decode(tt.data)
			if !errors.Is(err, tt.want) {
				t.Fatalf("Decode(% x) = %v; want an error that errors.Is matches with %v", tt.data, err, tt.want)
			}

			if !strings.Contains(err.Error(), tt.pos) {
				t.Errorf("Decode(% x) returned the error %q; it should name the byte where the record starts, %s, as in \"record at byte %s: ...\"",
					tt.data, err, tt.pos, tt.pos)
			}
		})
	}
}
