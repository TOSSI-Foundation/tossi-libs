// SPDX-FileCopyrightText: 2026 coRAN LABS Private Limited
// SPDX-FileCopyrightText: 2026 TOSSI Foundation
// SPDX-License-Identifier: Apache-2.0

package openapi_test

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/textproto"
	"os"
	"testing"

	"github.com/TOSSI-Foundation/Tossi-libs/openapi"
	"github.com/TOSSI-Foundation/Tossi-libs/openapi/models"
)

const contentTypeHeader = "Content-Type"

func addPart(t *testing.T, w *multipart.Writer, header textproto.MIMEHeader, body string) {
	t.Helper()
	p, err := w.CreatePart(header)
	if err == nil {
		_, err = p.Write([]byte(body))
	}
	if err != nil {
		t.Fatal(err)
	}
}

func readPart(t *testing.T, f **os.File) []byte {
	t.Helper()
	if f == nil || *f == nil {
		t.Fatal("binary part not bound")
	}
	defer os.Remove((*f).Name())
	defer (*f).Close()
	b, err := io.ReadAll(*f)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// A peer that is not built on this library picks its own Content-ID values and
// may leave the JSON root part without one (RFC 2387). The parts must still be
// bound by content type.
func TestDecodeMultipartForeignContentIDs(t *testing.T) {
	body := &bytes.Buffer{}
	w := multipart.NewWriter(body)
	addPart(t, w, textproto.MIMEHeader{contentTypeHeader: {"application/json"}},
		`{"n1MessageContainer":{"n1MessageClass":"LPP","n1MessageContent":{"contentId":"lpp-1"},`+
			`"nfId":"5c4e1f4a-0b9e-4b6e-9a43-2a0c1f6d7e11"},`+
			`"n2InfoContainer":{"n2InformationClass":"NRPPa","nrppaInfo":{"nfId":"5c4e1f4a-0b9e-4b6e-9a43-2a0c1f6d7e11",`+
			`"nrppaPdu":{"ngapIeType":"NRPPA_PDU","ngapData":{"contentId":"nrppa-1"}}}},"lcsCorrelationId":"42"}`)
	addPart(t, w, textproto.MIMEHeader{contentTypeHeader: {"application/vnd.3gpp.5gnas"}, "Content-Id": {"<lpp-1>"}},
		"\x01\x02\x03")
	addPart(t, w, textproto.MIMEHeader{contentTypeHeader: {"application/vnd.3gpp.ngap"}, "Content-Id": {"nrppa-1"}},
		"\x0a\x0b")
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}

	var req models.N1N2MessageTransferRequest
	req.JsonData = models.NewN1N2MessageTransferReqData()
	contentType := "multipart/related; boundary=" + w.Boundary()
	if err := openapi.Decode(&req, body.Bytes(), contentType); err != nil {
		t.Fatal(err)
	}

	if req.JsonData.GetLcsCorrelationId() != "42" {
		t.Fatalf("JSON root part not bound, lcsCorrelationId = %q", req.JsonData.GetLcsCorrelationId())
	}
	if req.JsonData.N2InfoContainer.GetN2InformationClass() != models.N2INFORMATIONCLASS_NRPPA {
		t.Fatalf("unexpected N2 class %q", req.JsonData.N2InfoContainer.GetN2InformationClass())
	}
	if got := readPart(t, req.BinaryDataN1Message); !bytes.Equal(got, []byte{0x01, 0x02, 0x03}) {
		t.Fatalf("N1 part = %x", got)
	}
	if got := readPart(t, req.BinaryDataN2Information); !bytes.Equal(got, []byte{0x0a, 0x0b}) {
		t.Fatalf("N2 part = %x", got)
	}
	if req.BinaryMtData != nil {
		t.Fatal("MT data must stay unset")
	}
}

// Bodies produced by MultipartEncode keep binding by name.
func TestDecodeMultipartRoundTrip(t *testing.T) {
	tmp, err := os.CreateTemp("", "n2")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmp.Name())
	if _, err = tmp.Write([]byte{0xca, 0xfe}); err == nil {
		_, err = tmp.Seek(0, io.SeekStart)
	}
	if err != nil {
		t.Fatal(err)
	}

	jsonData := models.N2InformationNotification{
		N2NotifySubscriptionId: "1",
		N2InfoContainer: &models.N2InfoContainer{
			N2InformationClass: models.N2INFORMATIONCLASS_NRPPA,
			NrppaInfo: &models.NrppaInformation{
				NfId:     "5c4e1f4a-0b9e-4b6e-9a43-2a0c1f6d7e11",
				NrppaPdu: models.N2InfoContent{NgapData: models.RefToBinaryData{ContentId: "binaryDataN2Information"}},
			},
		},
	}
	in := models.N2InfoNotifyRequest{JsonData: &jsonData, BinaryDataN2Information: &tmp}

	body := &bytes.Buffer{}
	contentType, err := openapi.MultipartEncode(&in, body)
	if err != nil {
		t.Fatal(err)
	}

	var out models.N2InfoNotifyRequest
	if err := openapi.Decode(&out, body.Bytes(), contentType); err != nil {
		t.Fatal(err)
	}
	if out.JsonData == nil || out.JsonData.N2NotifySubscriptionId != "1" {
		t.Fatal("JSON part not bound")
	}
	if got := readPart(t, out.BinaryDataN2Information); !bytes.Equal(got, []byte{0xca, 0xfe}) {
		t.Fatalf("N2 part = %x", got)
	}
}
