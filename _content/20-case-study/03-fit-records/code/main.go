package main

import (
	"errors"
	"fmt"
)

// Errors that Decode returns.
var (
	ErrNotFIT    = errors.New("not a FIT file")
	ErrTruncated = errors.New("truncated")
	ErrUndefined = errors.New("data record uses an undefined local message")
)

// FieldDef is one field in a definition record.
type FieldDef struct {
	Num      uint8
	Size     uint8 // in bytes
	BaseType uint8
}

// Definition is a definition record. It describes the layout of the data
// records that follow it under the same local message number.
type Definition struct {
	LocalNum  uint8
	BigEndian bool
	GlobalNum uint16
	Fields    []FieldDef
}

// DataSize is the size in bytes of one data record using this definition.
func (d *Definition) DataSize() int {
	n := 0
	for _, f := range d.Fields {
		n += int(f.Size)
	}

	return n
}

// Field is a field value inside a data record, kept as raw bytes.
type Field struct {
	Def FieldDef
	Raw []byte
}

// Message is one data record.
type Message struct {
	Def    *Definition
	Fields []Field
}

// Record is one record of the file, in file order. Exactly one of Def and
// Msg is set.
type Record struct {
	Def *Definition
	Msg *Message
}

// File is a decoded FIT file.
type File struct {
	ProtocolVersion uint8
	ProfileVersion  uint16
	Records         []Record
}

// IsFIT reports whether data starts with a 12- or 14-byte FIT header.
func IsFIT(data []byte) bool {
	return len(data) >= 12 && (data[0] == 12 || data[0] == 14) && string(data[8:12]) == ".FIT"
}

// Decode parses the header and the records of a FIT file. It does not check
// CRCs.
func Decode(data []byte) (*File, error) {
	// TODO:
	// 1. Check the header as in the previous lesson: ErrNotFIT, and an error
	//    wrapping ErrTruncated when the data runs past the end of the file.
	// 2. Keep the protocol and profile versions.
	// 3. Read records from the end of the header to the end of the data.
	//    Look at each record header byte:
	//    - bit 7 set: compressed timestamp header, not supported here;
	//    - bit 6 set: a definition (bit 5 set means developer fields, not
	//      supported here): decode it with decodeDefinition and remember it
	//      for its local message number;
	//    - otherwise a data record: decode it with decodeData and the
	//      definition remembered for its local number, or fail with ErrUndefined.
	//    Bits 0-3 hold the local message number.
	// 4. Append every record to Records in file order.
	return nil, errors.New("Decode is not written yet")
}

// decodeDefinition parses the definition record at the start of b, which
// begins after the record header byte, and returns it with its length in
// bytes.
func decodeDefinition(local uint8, b []byte) (*Definition, int, error) {
	// TODO: byte 0 is reserved, byte 1 is the architecture (1 means
	// big-endian), bytes 2-3 the global message number in that byte order,
	// byte 4 the number of fields, then three bytes per field: number, size,
	// base type. Return an error wrapping ErrTruncated if b is too short.
	return nil, 0, errors.New("decodeDefinition is not written yet")
}

// decodeData reads one data record laid out by def from the start of b,
// which begins after the record header byte, and returns it with its length
// in bytes. Raw holds copies, so a message does not change when the input
// does.
func decodeData(def *Definition, b []byte) (*Message, int, error) {
	size := def.DataSize()
	if len(b) < size {
		return nil, 0, fmt.Errorf("%w: data record needs %d bytes, %d left", ErrTruncated, size, len(b))
	}

	m := &Message{Def: def}
	p := 0

	for _, fd := range def.Fields {
		raw := make([]byte, fd.Size)
		copy(raw, b[p:p+int(fd.Size)])
		m.Fields = append(m.Fields, Field{Def: fd, Raw: raw})
		p += int(fd.Size)
	}

	return m, size, nil
}

// sample is a FIT file with a 12-byte header, 33 bytes of records and no CRC.
var sample = []byte{
	12, 0x10, 0xE1, 0x52, 33, 0, 0, 0, '.', 'F', 'I', 'T',
	// Definition, local 0: little-endian, global 0, two fields:
	// field 0 (1 byte, enum) and field 1 (2 bytes, uint16).
	0x40, 0, 0, 0x00, 0x00, 2, 0, 1, 0x00, 1, 2, 0x84,
	// Data, local 0: field 0 = 4, field 1 = 1.
	0x00, 4, 0x01, 0x00,
	// Definition, local 1: big-endian, global 0xFF00, one field:
	// field 7 (3 bytes, byte array).
	0x41, 0, 1, 0xFF, 0x00, 1, 7, 3, 0x0D,
	// Data, local 1.
	0x01, 0xAA, 0xBB, 0xCC,
	// Data, local 0 again.
	0x00, 5, 0x02, 0x00,
}

func main() {
	f, err := Decode(sample)
	if err != nil {
		fmt.Println("decode:", err)
		return
	}

	fmt.Printf("protocol %#x, profile %d, %d records\n", f.ProtocolVersion, f.ProfileVersion, len(f.Records))

	for _, r := range f.Records {
		if r.Def != nil {
			fmt.Printf("definition local %d: global %d, big-endian %v, fields %v\n",
				r.Def.LocalNum, r.Def.GlobalNum, r.Def.BigEndian, r.Def.Fields)
			continue
		}

		fmt.Printf("data local %d (global %d):", r.Msg.Def.LocalNum, r.Msg.Def.GlobalNum)

		for _, fld := range r.Msg.Fields {
			fmt.Printf(" %d=% x", fld.Def.Num, fld.Raw)
		}

		fmt.Println()
	}
}
