// SPDX-FileCopyrightText: 2026 coRAN LABS Private Limited
// SPDX-FileCopyrightText: 2026 TOSSI Foundation
// SPDX-License-Identifier: Apache-2.0

package ngapConvert

import (
	"fmt"
	"strconv"

	"github.com/TOSSI-Foundation/Tossi-libs/ngap/aper"
)

// GnbIdToHex encodes an NGAP gNB ID (BIT STRING of 22 to 32 bits, TS 38.413
// clause 9.3.1.6) as the gNBValue of TS 29.571 GNbId: the value in hex with
// padding zeros at the most significant end, so gNB ID 411 of 22 bits is
// "00019b". BitStringToHex keeps the bits left aligned and gives "00066c".
func GnbIdToHex(b *aper.BitString) string {
	n := int(b.BitLength)
	if n == 0 || n > 64 || len(b.Bytes) != (n+7)/8 {
		return ""
	}
	var v uint64
	for _, octet := range b.Bytes {
		v = v<<8 | uint64(octet)
	}
	v >>= uint(len(b.Bytes)*8 - n)
	return fmt.Sprintf("%0*x", (n+3)/4, v)
}

// HexToGnbId decodes a TS 29.571 gNBValue into an NGAP gNB ID of bitLength
// bits. It returns an empty bit string when the value does not fit.
func HexToGnbId(value string, bitLength int) aper.BitString {
	v, err := strconv.ParseUint(value, 16, 64)
	if err != nil || bitLength <= 0 || bitLength > 32 || v>>uint(bitLength) != 0 {
		return aper.BitString{}
	}
	n := (bitLength + 7) / 8
	v <<= uint(n*8 - bitLength)
	out := make([]byte, n)
	for i := n - 1; i >= 0; i-- {
		out[i] = byte(v)
		v >>= 8
	}
	return aper.BitString{Bytes: out, BitLength: uint64(bitLength)}
}
