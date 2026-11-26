package ifd_test

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/fkgi/gsmap"
	"github.com/fkgi/gsmap/ifd"
	"github.com/fkgi/teldata"
)

func TestUpdateLocationArgJSONAndASN1(t *testing.T) {
	imsi, err := teldata.ParseIMSI("123456789012345")
	if err != nil {
		t.Fatal(err)
	}
	msc := gsmap.AddressString{NatureOfAddress: teldata.International, NumberingPlan: teldata.ISDNTelephony}
	msc.Digits, _ = teldata.ParseTBCD("819011110001")
	vlr := gsmap.AddressString{NatureOfAddress: teldata.International, NumberingPlan: teldata.ISDNTelephony}
	vlr.Digits, _ = teldata.ParseTBCD("819022220002")

	arg := ifd.UpdateLocationArg{
		InvokeID:  5,
		IMSI:      imsi,
		MscNumber: msc,
		VlrNumber: vlr,
	}

	data, err := json.Marshal(arg)
	if err != nil {
		t.Fatal(err)
	}
	var gotJSON ifd.UpdateLocationArg
	if err := json.Unmarshal(data, &gotJSON); err != nil {
		t.Fatal(err)
	}
	if gotJSON.IMSI != imsi || gotJSON.MscNumber.String() != msc.String() {
		t.Fatalf("JSON round trip mismatch: %+v", gotJSON)
	}

	component, err := (ifd.UpdateLocationArg{}).Unmarshal(5, nil, bytes.NewBuffer(arg.MarshalParam()))
	if err != nil {
		t.Fatal(err)
	}
	got := component.(ifd.UpdateLocationArg)
	if got.IMSI != imsi || got.MscNumber.String() != msc.String() || got.VlrNumber.String() != vlr.String() {
		t.Fatalf("ASN.1 round trip mismatch: %+v", got)
	}
	if gsmap.ArgMap[2].Code() != 2 {
		t.Fatal("UpdateLocation-Arg was not registered")
	}
}

func TestReadyForSMArgAndResult(t *testing.T) {
	imsi, err := teldata.ParseIMSI("123456789012345")
	if err != nil {
		t.Fatal(err)
	}
	arg := ifd.ReadyForSmArg{InvokeID: 8, IMSI: imsi}
	component, err := (ifd.ReadyForSmArg{}).Unmarshal(8, nil, bytes.NewBuffer(arg.MarshalParam()))
	if err != nil {
		t.Fatal(err)
	}
	got := component.(ifd.ReadyForSmArg)
	if got.IMSI != imsi {
		t.Fatalf("unexpected IMSI: got %q, want %q", got.IMSI, imsi)
	}

	result := ifd.ReadyForSmRes{InvokeID: 8}
	decoded, err := (ifd.ReadyForSmRes{}).Unmarshal(8, bytes.NewBuffer(result.MarshalParam()))
	if err != nil {
		t.Fatal(err)
	}
	if decoded.GetInvokeID() != 8 {
		t.Fatalf("unexpected invoke ID: %d", decoded.GetInvokeID())
	}
}
