// SPDX-FileCopyrightText: 2026 coRAN LABS Private Limited
// SPDX-FileCopyrightText: 2026 TOSSI Foundation
// SPDX-License-Identifier: Apache-2.0

package models

import (
	"encoding/json"

	"github.com/TOSSI-Foundation/Tossi-libs/openapi"
	"go.mongodb.org/mongo-driver/v2/bson"
)

// checks if the SenfInfo type satisfies the MappedNullable interface at compile time
var _ openapi.MappedNullable = &SenfInfo{}

// SenfInfo Information of a SenF NF Instance (TS 29.510 V20.1.0 clause
// 6.1.6.2.143). The type of serviceArea is FFS in that version; it is a list
// of GeographicArea here, absent meaning any area of the network.
type SenfInfo struct {
	// SenF Service Area(s) served by the SenF instance.
	ServiceArea []GeographicArea `json:"serviceArea,omitempty" yaml:"serviceArea,omitempty"`
}

// NewSenfInfo instantiates a new SenfInfo object.
func NewSenfInfo() *SenfInfo {
	return &SenfInfo{}
}

// GetServiceArea returns the ServiceArea field value if set, zero value otherwise.
func (o *SenfInfo) GetServiceArea() []GeographicArea {
	if o == nil || openapi.IsNil(o.ServiceArea) {
		var ret []GeographicArea
		return ret
	}
	return o.ServiceArea
}

// GetServiceAreaOk returns a tuple with the ServiceArea field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SenfInfo) GetServiceAreaOk() ([]GeographicArea, bool) {
	if o == nil || openapi.IsNil(o.ServiceArea) {
		return nil, false
	}
	return o.ServiceArea, true
}

// HasServiceArea returns a boolean if a field has been set.
func (o *SenfInfo) HasServiceArea() bool {
	return o != nil && !openapi.IsNil(o.ServiceArea)
}

// SetServiceArea gets a reference to the given []GeographicArea and assigns it to the ServiceArea field.
func (o *SenfInfo) SetServiceArea(v []GeographicArea) {
	o.ServiceArea = v
}

func (o SenfInfo) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.ToMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SenfInfo) ToMap() (map[string]any, error) {
	toSerialize := map[string]any{}
	if !openapi.IsNil(o.ServiceArea) {
		toSerialize["serviceArea"] = o.ServiceArea
	}
	return toSerialize, nil
}

// MarshalBSON stores SenfInfo in its TS 29.510 JSON form. The default BSON
// coding of the GeographicArea oneOf wrapper keeps the Go field layout
// (one key per shape), which a JSON decoder of the stored document, such
// as NRF discovery, cannot read back.
func (o SenfInfo) MarshalBSON() ([]byte, error) {
	j, err := json.Marshal(o)
	if err != nil {
		return nil, err
	}
	var d bson.D
	if err := bson.UnmarshalExtJSON(j, false, &d); err != nil {
		return nil, err
	}
	return bson.Marshal(d)
}

// UnmarshalBSON reads what MarshalBSON stores.
func (o *SenfInfo) UnmarshalBSON(data []byte) error {
	var d bson.D
	if err := bson.Unmarshal(data, &d); err != nil {
		return err
	}
	j, err := bson.MarshalExtJSON(d, false, false)
	if err != nil {
		return err
	}
	*o = SenfInfo{}
	return json.Unmarshal(j, o)
}

type NullableSenfInfo struct {
	value *SenfInfo
	isSet bool
}

func (v NullableSenfInfo) Get() *SenfInfo {
	return v.value
}

func (v *NullableSenfInfo) Set(val *SenfInfo) {
	v.value = val
	v.isSet = true
}

func (v NullableSenfInfo) IsSet() bool {
	return v.isSet
}

func (v *NullableSenfInfo) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableSenfInfo(val *SenfInfo) *NullableSenfInfo {
	return &NullableSenfInfo{value: val, isSet: true}
}

func (v NullableSenfInfo) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableSenfInfo) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
