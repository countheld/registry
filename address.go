package registry

import (
	"encoding/base32"
	"encoding/binary"
	"errors"
)

// contractVersion is the first byte of every Stellar contract address. It is what makes them start with C.
const contractVersion = 2 << 3

// checkContractAddress reports why s is not a contract address, or nil if it is one.
// The last two bytes are a checksum, so a mistyped address is caught here.
func checkContractAddress(s string) error {
	raw, err := base32.StdEncoding.DecodeString(s)
	if err != nil || len(raw) != 35 {
		return errors.New("is not a Stellar address")
	}
	if raw[0] != contractVersion {
		return errors.New("is not a contract address (they start with C)")
	}
	if crc16(raw[:33]) != binary.LittleEndian.Uint16(raw[33:]) {
		return errors.New("has a wrong checksum: check for a typing mistake")
	}
	return nil
}

// crc16 is the CRC-16/XMODEM checksum Stellar addresses use.
func crc16(data []byte) uint16 {
	var crc uint16
	for _, b := range data {
		crc ^= uint16(b) << 8
		for range 8 {
			if crc&0x8000 != 0 {
				crc = crc<<1 ^ 0x1021
			} else {
				crc <<= 1
			}
		}
	}
	return crc
}
