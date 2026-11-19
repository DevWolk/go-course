package main

import (
	"encoding/binary"
	"errors"
	"fmt"
)

// Errors that Decode returns.
var (
	ErrNotFIT    = errors.New("not a FIT file")
	ErrTruncated = errors.New("truncated")
	ErrUndefined = errors.New("data record uses an undefined local message")
	ErrHeaderCRC = errors.New("header CRC mismatch")
	ErrFileCRC   = errors.New("file CRC mismatch")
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

// Field returns the field with the given number.
func (m *Message) Field(num uint8) (*Field, bool) {
	for i := range m.Fields {
		if m.Fields[i].Def.Num == num {
			return &m.Fields[i], true
		}
	}

	return nil, false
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

var crcTable = [16]uint16{
	0x0000, 0xCC01, 0xD801, 0x1400, 0xF001, 0x3C00, 0x2800, 0xE401,
	0xA001, 0x6C00, 0x7800, 0xB401, 0x5000, 0x9C01, 0x8801, 0x4400,
}

// CRC computes the FIT CRC-16 of data.
func CRC(data []byte) uint16 {
	var crc uint16
	for _, b := range data {
		crc = crcNibble(crc, b&0x0F)
		crc = crcNibble(crc, b>>4)
	}

	return crc
}

func crcNibble(crc uint16, n byte) uint16 {
	tmp := crcTable[crc&0x0F]
	crc = (crc >> 4) & 0x0FFF

	return crc ^ tmp ^ crcTable[n]
}

// Decode parses a FIT file. A CRC mismatch is returned as an error together
// with the decoded file, so that a damaged file can still be inspected.
func Decode(data []byte) (*File, error) {
	if !IsFIT(data) {
		return nil, ErrNotFIT
	}

	hdrSize := int(data[0])
	dataSize := int(binary.LittleEndian.Uint32(data[4:8]))

	end := hdrSize + dataSize
	if end > len(data) {
		return nil, fmt.Errorf("%w: data ends at byte %d, file has %d bytes", ErrTruncated, end, len(data))
	}

	f := &File{ProtocolVersion: data[1], ProfileVersion: binary.LittleEndian.Uint16(data[2:4])}
	defs := map[uint8]*Definition{}

	crcErr := checkCRCs(data, hdrSize, end)

	for p := hdrSize; p < end; {
		n, err := decodeRecord(f, defs, data[p:end])
		if err != nil {
			return f, fmt.Errorf("record at byte %d: %w", p, err)
		}

		p += n
	}

	return f, crcErr
}

// checkCRCs verifies a non-zero header CRC and the file CRC when present.
func checkCRCs(data []byte, hdrSize, end int) error {
	if hdrSize == 14 {
		want := binary.LittleEndian.Uint16(data[12:14])
		if want != 0 && CRC(data[:12]) != want {
			return ErrHeaderCRC
		}
	}

	if end+2 <= len(data) && CRC(data[:end]) != binary.LittleEndian.Uint16(data[end:end+2]) {
		return ErrFileCRC
	}

	return nil
}

// decodeRecord parses the record at the start of b, header byte included,
// appends it to f and returns its length in bytes.
func decodeRecord(f *File, defs map[uint8]*Definition, b []byte) (int, error) {
	h := b[0]
	local := h & 0x0F

	switch {
	case h&0x80 != 0:
		return 0, fmt.Errorf("compressed timestamp header: %w", errors.ErrUnsupported)
	case h&0x40 != 0 && h&0x20 != 0:
		return 0, fmt.Errorf("developer fields: %w", errors.ErrUnsupported)
	case h&0x40 != 0:
		def, n, err := decodeDefinition(local, b[1:])
		if err != nil {
			return 0, err
		}

		defs[local] = def
		f.Records = append(f.Records, Record{Def: def})

		return 1 + n, nil
	}

	def, ok := defs[local]
	if !ok {
		return 0, fmt.Errorf("%w %d", ErrUndefined, local)
	}

	msg, n, err := decodeData(def, b[1:])
	if err != nil {
		return 0, err
	}

	f.Records = append(f.Records, Record{Msg: msg})

	return 1 + n, nil
}

// decodeDefinition parses the definition record at the start of b, which
// begins after the record header byte, and returns it with its length in
// bytes.
func decodeDefinition(local uint8, b []byte) (*Definition, int, error) {
	if len(b) < 5 {
		return nil, 0, fmt.Errorf("%w: definition needs 5 bytes, %d left", ErrTruncated, len(b))
	}

	d := &Definition{LocalNum: local, BigEndian: b[1] == 1}

	var order binary.ByteOrder = binary.LittleEndian
	if d.BigEndian {
		order = binary.BigEndian
	}

	d.GlobalNum = order.Uint16(b[2:4])

	end := 5 + 3*int(b[4])
	if len(b) < end {
		return nil, 0, fmt.Errorf("%w: definition needs %d bytes, %d left", ErrTruncated, end, len(b))
	}

	for p := 5; p < end; p += 3 {
		d.Fields = append(d.Fields, FieldDef{Num: b[p], Size: b[p+1], BaseType: b[p+2]})
	}

	return d, end, nil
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

// Encode writes the file with a 14-byte header, the records in order with
// their bytes unchanged, and fresh header and file CRCs.
func (f *File) Encode() []byte {
	var body []byte

	for _, r := range f.Records {
		if r.Def != nil {
			body = appendDefinition(body, r.Def)
		} else {
			body = appendData(body, r.Msg)
		}
	}

	out := make([]byte, 0, 14+len(body)+2)
	out = append(out, 14, f.ProtocolVersion)
	out = binary.LittleEndian.AppendUint16(out, f.ProfileVersion)
	out = binary.LittleEndian.AppendUint32(out, uint32(len(body)))
	out = append(out, ".FIT"...)
	out = binary.LittleEndian.AppendUint16(out, CRC(out))
	out = append(out, body...)

	return binary.LittleEndian.AppendUint16(out, CRC(out))
}

// appendDefinition appends a definition record, header byte included.
func appendDefinition(dst []byte, d *Definition) []byte {
	var order binary.AppendByteOrder = binary.LittleEndian

	arch := byte(0)
	if d.BigEndian {
		order = binary.BigEndian
		arch = 1
	}

	dst = append(dst, 0x40|d.LocalNum&0x0F, 0, arch)
	dst = order.AppendUint16(dst, d.GlobalNum)
	dst = append(dst, byte(len(d.Fields)))

	for _, fd := range d.Fields {
		dst = append(dst, fd.Num, fd.Size, fd.BaseType)
	}

	return dst
}

// appendData appends a data record, header byte included.
func appendData(dst []byte, m *Message) []byte {
	dst = append(dst, m.Def.LocalNum&0x0F)

	for _, f := range m.Fields {
		dst = append(dst, f.Raw...)
	}

	return dst
}

// sampleFile returns a FIT file with a 14-byte header, both CRCs, a message
// the program knows (global 0) and one it does not (global 0xFF00).
func sampleFile() []byte {
	records := []byte{
		// Definition, local 0: little-endian, global 0, field 0 (1 byte,
		// enum) and field 1 (2 bytes, uint16).
		0x40, 0, 0, 0x00, 0x00, 2, 0, 1, 0x00, 1, 2, 0x84,
		// Data, local 0: field 0 = 4, field 1 = 1.
		0x00, 4, 0x01, 0x00,
		// Definition, local 1: big-endian, global 0xFF00, field 7 (3 bytes,
		// byte array) and field 200 (2 bytes, base type 0x55).
		0x41, 0, 1, 0xFF, 0x00, 2, 7, 3, 0x0D, 200, 2, 0x55,
		// Data, local 1.
		0x01, 0xAA, 0xBB, 0xCC, 0x12, 0x34,
	}

	b := []byte{14, 0x10, 0xE1, 0x52, 0, 0, 0, 0, '.', 'F', 'I', 'T'}
	binary.LittleEndian.PutUint32(b[4:8], uint32(len(records)))
	b = binary.LittleEndian.AppendUint16(b, CRC(b))
	b = append(b, records...)

	return binary.LittleEndian.AppendUint16(b, CRC(b))
}

func main() {
	in := sampleFile()

	f, err := Decode(in)
	if err != nil {
		fmt.Println("decode:", err)
		return
	}

	// Change field 1 of the first data record, a little-endian uint16, to 2.
	fld, ok := f.Records[1].Msg.Field(1)
	if !ok {
		fmt.Println("no field 1")
		return
	}

	binary.LittleEndian.PutUint16(fld.Raw, 2)

	out := f.Encode()
	if len(out) != len(in) {
		fmt.Printf("encoded %d bytes; the input has %d\n", len(out), len(in))
		return
	}

	for i := range in {
		if in[i] != out[i] {
			fmt.Printf("byte %2d: %02x -> %02x\n", i, in[i], out[i])
		}
	}

	if _, err := Decode(out); err != nil {
		fmt.Println("decode the result:", err)
		return
	}

	fmt.Println("the result decodes with valid CRCs")
}
