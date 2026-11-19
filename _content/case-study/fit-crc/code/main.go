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
	return 0 // TODO: start at 0 and feed each byte, low four bits first
}

// IsFIT reports whether data starts with a 12- or 14-byte FIT header.
func IsFIT(data []byte) bool {
	return len(data) >= 12 && (data[0] == 12 || data[0] == 14) && string(data[8:12]) == ".FIT"
}

// Check verifies a FIT file: the header CRC of a 14-byte header unless it is
// 0, and the file CRC after the data when the file has one.
func Check(data []byte) error {
	// TODO:
	// 1. Return ErrNotFIT unless IsFIT(data).
	// 2. The data ends at header size + data size (bytes 4-7, little-endian).
	//    Return an error wrapping ErrTruncated if that is past the end of data.
	// 3. In a 14-byte header, bytes 12-13 hold the CRC of bytes 0-11.
	//    Return ErrHeaderCRC if it is not 0 and does not match.
	// 4. If two more bytes follow the data, they hold the CRC of everything
	//    before them. Return ErrFileCRC if it does not match.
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
