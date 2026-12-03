// SPDX-FileCopyrightText: 2026 coRAN LABS Private Limited
// SPDX-FileCopyrightText: 2026 TOSSI Foundation
// SPDX-License-Identifier: Apache-2.0

package models_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/TOSSI-Foundation/Tossi-libs/openapi/models"
)

// TS 29.571 clause 5.4.4.28: plmnId, gNbId, ... and no null members.
func TestGlobalRanNodeIdJSONNames(t *testing.T) {
	g := models.GlobalRanNodeId{
		PlmnId: models.PlmnId{Mcc: "001", Mnc: "01"},
		GNbId:  &models.GNbId{BitLength: 22, GNBValue: "000001"},
	}
	b, err := json.Marshal(g)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"gNbId":{"bitLength":22,"gNBValue":"000001"},"plmnId":{"mcc":"001","mnc":"01"}}`
	if string(b) != want {
		t.Fatalf("got %s\nwant %s", b, want)
	}
	var back models.GlobalRanNodeId
	if err = json.Unmarshal(b, &back); err != nil || back.GNbId == nil || back.GNbId.GNBValue != "000001" {
		t.Fatalf("round trip: %+v %v", back, err)
	}
	// Inside a list and inside a Nullable wrapper.
	req := models.N2InformationTransferReqData{GlobalRanNodeList: []models.GlobalRanNodeId{g}}
	if b, err = json.Marshal(req); err != nil || !strings.Contains(string(b), `"globalRanNodeList":[`+want+`]`) {
		t.Fatalf("list encoding %s %v", b, err)
	}
	n := models.N2InformationNotification{N2NotifySubscriptionId: "1"}
	n.SetRanNodeId(g)
	if b, err = json.Marshal(n); err != nil || !strings.Contains(string(b), `"ranNodeId":{"gNbId"`) {
		t.Fatalf("nullable encoding %s", b)
	}
}
