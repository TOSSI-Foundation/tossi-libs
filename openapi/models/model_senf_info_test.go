// SPDX-FileCopyrightText: 2026 coRAN LABS Private Limited
// SPDX-FileCopyrightText: 2026 TOSSI Foundation
// SPDX-License-Identifier: Apache-2.0

package models

import (
	"encoding/json"
	"reflect"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// A SenF profile (TS 29.510 V20.1.0: NF type SENF, service nsenf-sensing,
// senfInfo) decodes and keeps its senfInfo through ToMap.
func TestSenfProfile(t *testing.T) {
	raw := []byte(`{"nfInstanceId":"9b2b6a3e-5c1d-4f7e-8a2b-3c4d5e6f7a80","nfType":"SENF","nfStatus":"REGISTERED",
	"nfServices":[{"serviceInstanceId":"nsenf-sensing-1","serviceName":"nsenf-sensing","versions":[{"apiVersionInUri":"v1","apiFullVersion":"1.0.0-alpha.1"}],"scheme":"http","nfServiceStatus":"REGISTERED"}],
	"senfInfo":{"serviceArea":[{"shape":"POINT_UNCERTAINTY_CIRCLE","point":{"lat":48.1,"lon":11.6},"uncertainty":3000}]}}`)
	var p NFProfile
	if err := json.Unmarshal(raw, &p); err != nil {
		t.Fatal(err)
	}
	if p.NfType != NFTYPE_SENF || p.NfServices[0].ServiceName != SERVICENAME_NSENF_SENSING {
		t.Fatalf("type %s service %s", p.NfType, p.NfServices[0].ServiceName)
	}
	if !p.HasSenfInfo() || len(p.SenfInfo.GetServiceArea()) != 1 {
		t.Fatalf("senfInfo %+v", p.SenfInfo)
	}
	m, err := p.ToMap()
	if err != nil {
		t.Fatal(err)
	}
	out, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	var back map[string]any
	if err := json.Unmarshal(out, &back); err != nil {
		t.Fatal(err)
	}
	si, ok := back["senfInfo"].(map[string]any)
	if !ok || len(si["serviceArea"].([]any)) != 1 || back["nfType"] != "SENF" {
		t.Fatalf("serialized %s", out)
	}
	var bad NFType
	if err := json.Unmarshal([]byte(`"SENFX"`), &bad); err == nil {
		t.Fatal("unknown NF type accepted")
	}
}

func TestSenfInfoBSONKeepsJSONForm(t *testing.T) {
	var in SenfInfo
	src := `{"serviceArea":[{"shape":"POINT_UNCERTAINTY_CIRCLE","point":{"lat":48.1,"lon":11.6},"uncertainty":1500},` +
		`{"shape":"POLYGON","pointList":[{"lat":48,"lon":11},{"lat":48,"lon":11.1},{"lat":48.1,"lon":11}]}]}`
	if err := json.Unmarshal([]byte(src), &in); err != nil {
		t.Fatal(err)
	}
	raw, err := bson.Marshal(struct {
		SenfInfo *SenfInfo `bson:"senfinfo"`
	}{&in})
	if err != nil {
		t.Fatal(err)
	}
	// stored form: the JSON attribute names, one document per area
	var doc bson.M
	if err = bson.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	j, err := json.Marshal(doc["senfinfo"])
	if err != nil {
		t.Fatal(err)
	}
	var stored, want any
	if err = json.Unmarshal(j, &stored); err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal([]byte(src), &want); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(stored, want) {
		t.Fatalf("stored %s", j)
	}
	// and back
	var out struct {
		SenfInfo *SenfInfo `bson:"senfinfo"`
	}
	if err = bson.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(out.SenfInfo, &in) {
		t.Fatalf("round trip %+v", out.SenfInfo)
	}
}
