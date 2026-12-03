// SPDX-FileCopyrightText: 2026 coRAN LABS Private Limited
// SPDX-FileCopyrightText: 2026 TOSSI Foundation
// SPDX-License-Identifier: Apache-2.0

package ngapConvert

import (
	"bytes"
	"testing"

	"github.com/TOSSI-Foundation/Tossi-libs/ngap/aper"
	"github.com/TOSSI-Foundation/Tossi-libs/ngap/ngapType"
	"github.com/TOSSI-Foundation/Tossi-libs/openapi/models"
)

// TS 29.571 clause 5.4.4.36: padding at the most significant end.
func TestGnbIdHex(t *testing.T) {
	cases := []struct {
		bits  aper.BitString
		value string
	}{
		{aper.BitString{Bytes: []byte{0x00, 0x06, 0x6c}, BitLength: 22}, "00019b"}, // gNB ID 411
		{aper.BitString{Bytes: []byte{0xff, 0xff, 0xfc}, BitLength: 22}, "3fffff"},
		{aper.BitString{Bytes: []byte{0x00, 0x00, 0x01}, BitLength: 24}, "000001"},
		{aper.BitString{Bytes: []byte{0x12, 0x34, 0x56, 0x78}, BitLength: 25}, "02468ac"},
		{aper.BitString{Bytes: []byte{0xde, 0xad, 0xbe, 0xef}, BitLength: 32}, "deadbeef"},
	}
	for _, c := range cases {
		if got := GnbIdToHex(&c.bits); got != c.value {
			t.Errorf("GnbIdToHex(%x/%d) = %q, want %q", c.bits.Bytes, c.bits.BitLength, got, c.value)
		}
		back := HexToGnbId(c.value, int(c.bits.BitLength))
		want := append([]byte(nil), c.bits.Bytes...)
		if r := c.bits.BitLength % 8; r != 0 {
			want[len(want)-1] &= byte(0xff) << (8 - r)
		}
		if back.BitLength != c.bits.BitLength || !bytes.Equal(back.Bytes, want) {
			t.Errorf("HexToGnbId(%q) = %x/%d, want %x", c.value, back.Bytes, back.BitLength, want)
		}
	}
	for _, bad := range []struct {
		value string
		bits  int
	}{{"400000", 22}, {"xyz", 22}, {"01", 0}, {"01", 33}} {
		if b := HexToGnbId(bad.value, bad.bits); b.BitLength != 0 {
			t.Errorf("HexToGnbId(%q, %d) accepted", bad.value, bad.bits)
		}
	}
}

func TestGnbIdRoundTripThroughModels(t *testing.T) {
	in := ngapType.GlobalRANNodeID{
		Present: ngapType.GlobalRANNodeIDPresentGlobalGNBID,
		GlobalGNBID: &ngapType.GlobalGNBID{
			PLMNIdentity: ngapType.PLMNIdentity{Value: []byte{0x00, 0xf1, 0x10}},
			GNBID: ngapType.GNBID{
				Present: ngapType.GNBIDPresentGNBID,
				GNBID:   &aper.BitString{Bytes: []byte{0x00, 0x06, 0x6c}, BitLength: 22},
			},
		},
	}
	ranID, err := RanIdToModels(in)
	if err != nil {
		t.Fatal(err)
	}
	if ranID.GNbId.GNBValue != "00019b" || ranID.GNbId.BitLength != 22 {
		t.Fatalf("gNB ID %+v", ranID.GNbId)
	}
	out := RanIDToNgap(models.GlobalRanNodeId{PlmnId: ranID.PlmnId, GNbId: ranID.GNbId})
	if got := out.GlobalGNBID.GNBID.GNBID; got.BitLength != 22 || !bytes.Equal(got.Bytes, []byte{0x00, 0x06, 0x6c}) {
		t.Fatalf("back to NGAP %x/%d", got.Bytes, got.BitLength)
	}
}
