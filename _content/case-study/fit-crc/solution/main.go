package main

import (
	"encoding/binary"
	"errors"
	"fmt"
)

// Errors that Check returns.
var (
	ErrNotFIT    = errors.New("not a FIT file")
	ErrTruncated = errors.New("file is shorter than its header says")
	ErrHeaderCRC = errors.New("header CRC mismatch")
	ErrFileCRC   = errors.New("file CRC mismatch")
)

// crcTable[i] is the CRC change caused by the four-bit value i.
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

// crcNibble feeds the four-bit value n into crc.
func crcNibble(crc uint16, n byte) uint16 {
	tmp := crcTable[crc&0x0F]
	crc = (crc >> 4) & 0x0FFF

	return crc ^ tmp ^ crcTable[n]
}

// IsFIT reports whether data starts with a 12- or 14-byte FIT header.
func IsFIT(data []byte) bool {
	return len(data) >= 12 && (data[0] == 12 || data[0] == 14) && string(data[8:12]) == ".FIT"
}

// Check verifies a FIT file: the header CRC of a 14-byte header unless it is
// 0, and the file CRC after the data when the file has one.
func Check(data []byte) error {
	if !IsFIT(data) {
		return ErrNotFIT
	}

	hdrSize := int(data[0])
	dataSize := int(binary.LittleEndian.Uint32(data[4:8]))

	end := hdrSize + dataSize
	if end > len(data) {
		return fmt.Errorf("%w: data ends at byte %d, file has %d bytes", ErrTruncated, end, len(data))
	}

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

func main() {
	// A 14-byte header for 3 bytes of data, the data, and room for the CRCs.
	file := []byte{
		14, 0x10, 0x5D, 0x52, 3, 0, 0, 0, '.', 'F', 'I', 'T', 0, 0,
		0x01, 0x02, 0x03,
		0, 0,
	}
	binary.LittleEndian.PutUint16(file[12:14], CRC(file[:12]))
	binary.LittleEndian.PutUint16(file[17:19], CRC(file[:17]))

	fmt.Printf("header CRC %#04x, file CRC %#04x\n", CRC(file[:12]), CRC(file[:17]))
	fmt.Println("intact: ", Check(file))

	file[15] ^= 0x01 // flip one bit of the data
	fmt.Println("damaged:", Check(file))
}
