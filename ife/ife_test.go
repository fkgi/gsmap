package ife_test

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/fkgi/gsmap"
	"github.com/fkgi/gsmap/ife"
	"github.com/fkgi/teldata"
)

func TestMTForwardSMJSONAndASN1(t *testing.T) {
	imsi, err := teldata.ParseIMSI("123456789012345")
	if err != nil {
		t.Fatal(err)
	}
	sc := gsmap.AddressString{
		NatureOfAddress: teldata.International,
		NumberingPlan:   teldata.ISDNTelephony,
	}
	sc.Digits, _ = teldata.ParseTBCD("0987")

	arg := ife.MTForwardSMArg{
		InvokeID: 4,
		SMRPDA:   ife.RpIMSI{IMSI: imsi},
		SMRPOA:   ife.RpSCAddress{SCAddr: sc},
		SMRPUI:   gsmap.OctetString{0x01, 0x02},
		MMS:      true,
	}

	data, err := json.Marshal(arg)
	if err != nil {
		t.Fatal(err)
	}
	component, err := (ife.MTForwardSMArg{}).NewFromJSON(data, arg.InvokeID)
	if err != nil {
		t.Fatal(err)
	}
	gotJSON := component.(ife.MTForwardSMArg)
	gotDA, ok := gotJSON.SMRPDA.(ife.RpIMSI)
	if !ok || gotDA.IMSI != imsi {
		t.Fatalf("unexpected JSON sm-RP-DA: %T %+v", gotJSON.SMRPDA, gotJSON.SMRPDA)
	}

	component, err = (ife.MTForwardSMArg{}).Unmarshal(4, nil, bytes.NewBuffer(arg.MarshalParam()))
	if err != nil {
		t.Fatal(err)
	}
	got := component.(ife.MTForwardSMArg)
	gotDA, ok = got.SMRPDA.(ife.RpIMSI)
	if !ok || gotDA.IMSI != imsi {
		t.Fatalf("unexpected ASN.1 sm-RP-DA: %T %+v", got.SMRPDA, got.SMRPDA)
	}
	if got.MMS != true || !bytes.Equal(got.SMRPUI, arg.SMRPUI) {
		t.Fatalf("ASN.1 fields mismatch: %+v", got)
	}
	if gsmap.ArgMap[44].Code() != 44 {
		t.Fatal("MT-ForwardSM-Arg was not registered")
	}
}

func TestMOForwardSMJSON(t *testing.T) {
	msisdn := gsmap.AddressString{
		NatureOfAddress: teldata.International,
		NumberingPlan:   teldata.ISDNTelephony,
	}
	msisdn.Digits, _ = teldata.ParseTBCD("819011110001")
	arg := ife.MOForwardSMArg{
		InvokeID: 6,
		SMRPDA:   ife.RpSCAddress{SCAddr: msisdn},
		SMRPOA:   ife.RpMSISDN{MSISDN: msisdn},
	}

	data, err := json.Marshal(arg)
	if err != nil {
		t.Fatal(err)
	}
	component, err := (ife.MOForwardSMArg{}).NewFromJSON(data, arg.InvokeID)
	if err != nil {
		t.Fatal(err)
	}
	got := component.(ife.MOForwardSMArg)
	if _, ok := got.SMRPDA.(ife.RpSCAddress); !ok {
		t.Fatalf("unexpected sm-RP-DA type: %T", got.SMRPDA)
	}
	if _, ok := got.SMRPOA.(ife.RpMSISDN); !ok {
		t.Fatalf("unexpected sm-RP-OA type: %T", got.SMRPOA)
	}
}
