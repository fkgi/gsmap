package ifc

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/fkgi/gsmap"
	"github.com/fkgi/teldata"
)

func testAddress(digits string) gsmap.AddressString {
	address := gsmap.AddressString{
		NatureOfAddress: teldata.International,
		NumberingPlan:   teldata.ISDNTelephony,
	}
	address.Digits, _ = teldata.ParseTBCD(digits)
	return address
}

func testIMSI() teldata.IMSI {
	imsi, _ := teldata.ParseIMSI("123456789012345")
	return imsi
}

func testLMSI() teldata.LMSI {
	lmsi, _ := teldata.DecodeLMSI([]byte{0x12, 0x34, 0x56, 0x78})
	return lmsi
}

func testJSONRoundTrip(t *testing.T, name string, value any) {
	t.Helper()
	t.Run(name+"/JSON", func(t *testing.T) {
		data, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		got := reflect.New(reflect.TypeOf(value))
		if err := json.Unmarshal(data, got.Interface()); err != nil {
			t.Fatalf("invalid JSON: %v (data=%s)", err, data)
		}
		if got.Elem().Type() != reflect.TypeOf(value) {
			t.Fatalf("type mismatch: got %T, want %T", got.Interface(), value)
		}
	})
}

func TestAllIfcStructJSONShape(t *testing.T) {
	address := testAddress("819011110001")
	tele := uint8(17)
	location := LocationInfoWithLMSI{
		NodeNumber: NodeNumber{Address: address, IsGPRS: true},
		LMSI:       testLMSI(),
		AdditionalNumber: NodeNumber{
			Address: address,
			IsGPRS:  true,
		},
	}

	testJSONRoundTrip(t, "LocationInfoWithLMSI", location)
	testJSONRoundTrip(t, "NodeNumber", NodeNumber{Address: address, IsGPRS: true})
	testJSONRoundTrip(t, "RoutingInfoForSmArg", RoutingInfoForSmArg{
		InvokeID: 1, MSISDN: address, SMRPPRI: true, CenterAddr: address,
		Teleservice: &tele, SupportGPRS: true, SMRPMTI: MTI_StatusReport,
		SMRPSMEA: gsmap.OctetString{1, 2, 3},
	})
	testJSONRoundTrip(t, "RoutingInfoForSmRes", RoutingInfoForSmRes{
		InvokeID: 1, IMSI: testIMSI(), LocationInfo: location, MWD: true,
	})
	testJSONRoundTrip(t, "ReportSmDeliveryStatusArg", ReportSmDeliveryStatusArg{
		InvokeID: 1, MSISDN: address, CenterAddr: address,
		Outcome: SuccessfulTransfer, AbsentDiag: gsmap.TempUnavailable,
		SupportGPRS: true, OutcomeIsGPRS: true,
		AdditionalOutcome: SuccessfulTransfer,
		AdditionalDiag:    gsmap.TempUnavailable,
	})
	testJSONRoundTrip(t, "ReportSmDeliveryStatusRes", ReportSmDeliveryStatusRes{
		InvokeID: 1, MSISDN: address,
	})
	testJSONRoundTrip(t, "MessageWaitingListFull", MessageWaitingListFull{InvokeID: 1})
	testJSONRoundTrip(t, "InformServiceCentreArg", InformServiceCentreArg{
		InvokeID: 1, MSISDN: address,
		MWStatus: MWStatus(0xf0),
	})
	testJSONRoundTrip(t, "AlertServiceCentreWithoutResult", AlertServiceCentreWithoutResult{
		InvokeID: 1, MSISDN: address, CenterAddr: address,
	})
	testJSONRoundTrip(t, "AlertServiceCentreArg", AlertServiceCentreArg{
		InvokeID: 1, MSISDN: address, CenterAddr: address,
	})
}

func TestAllIfcParameterTypeJSONAndBinary(t *testing.T) {
	t.Run("Outcome", func(t *testing.T) {
		for _, value := range []Outcome{MemoryCapacityExceeded, AbsentSubscriber, SuccessfulTransfer} {
			data, err := json.Marshal(value)
			if err != nil {
				t.Fatal(err)
			}
			var got Outcome
			if err := json.Unmarshal(data, &got); err != nil {
				t.Fatal(err)
			}
			if got != value {
				t.Fatalf("JSON mismatch: got %s, want %s", got, value)
			}
			var decoded Outcome
			if err := decoded.unmarshal(value.marshal()); err != nil {
				t.Fatal(err)
			}
			if decoded != value {
				t.Fatalf("binary mismatch: got %s, want %s", decoded, value)
			}
		}
	})

	t.Run("MWStatus", func(t *testing.T) {
		value := MWStatus(0xf0)
		data, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		var got MWStatus
		if err := json.Unmarshal(data, &got); err != nil {
			t.Fatal(err)
		}
		if got != value {
			t.Fatalf("JSON mismatch: got %#x, want %#x", got, value)
		}
		var decoded MWStatus
		if err := decoded.unmarshal(value.marshal()); err != nil {
			t.Fatal(err)
		}
		if decoded != value {
			t.Fatalf("binary mismatch: got %#x, want %#x", decoded, value)
		}
	})

	t.Run("SMRPMTI", func(t *testing.T) {
		for _, value := range []SMRPMTI{MTI_Deliver, MTI_StatusReport} {
			data, err := json.Marshal(value)
			if err != nil {
				t.Fatal(err)
			}
			var got SMRPMTI
			if err := json.Unmarshal(data, &got); err != nil {
				t.Fatal(err)
			}
			if got != value {
				t.Fatalf("JSON mismatch: got %s, want %s", got, value)
			}
			var decoded SMRPMTI
			if err := decoded.unmarshal(value.marshal()); err != nil {
				t.Fatal(err)
			}
			if decoded != value {
				t.Fatalf("binary mismatch: got %s, want %s", decoded, value)
			}
		}
	})

	t.Run("LocationInfoWithLMSI", func(t *testing.T) {
		address := testAddress("819011110001")
		location := LocationInfoWithLMSI{
			RoamingNumber: address,
			LMSI:          testLMSI(),
		}

		data, err := json.Marshal(location)
		if err != nil {
			t.Fatal(err)
		}
		var got LocationInfoWithLMSI
		if err := json.Unmarshal(data, &got); err != nil {
			t.Fatal(err)
		}
		if got.RoamingNumber.String() != location.RoamingNumber.String() {
			t.Fatalf("JSON mismatch: got %q, want %q",
				got.RoamingNumber, location.RoamingNumber)
		}

		var decoded LocationInfoWithLMSI
		if err := decoded.unmarshal(location.marshal()); err != nil {
			t.Fatal(err)
		}
		if decoded.RoamingNumber.String() != location.RoamingNumber.String() ||
			decoded.LMSI.String() != location.LMSI.String() {
			t.Fatalf("binary mismatch: got %+v, want %+v", decoded, location)
		}
	})
}

func TestRoutingInfoForSmArgJSONAndBinary(t *testing.T) {
	address := testAddress("819011110001")
	tele := uint8(17)
	arg := RoutingInfoForSmArg{
		InvokeID: 10, MSISDN: address, SMRPPRI: true, CenterAddr: address,
		Teleservice: &tele, SupportGPRS: true, SMRPMTI: MTI_StatusReport,
		SMRPSMEA: gsmap.OctetString{1, 2, 3},
	}

	data, err := json.Marshal(arg)
	if err != nil {
		t.Fatal(err)
	}
	component, err := (RoutingInfoForSmArg{}).NewFromJSON(data, 10)
	if err != nil {
		t.Fatal(err)
	}
	gotJSON := component.(RoutingInfoForSmArg)
	if gotJSON.MSISDN.String() != arg.MSISDN.String() ||
		gotJSON.SMRPMTI != arg.SMRPMTI {
		t.Fatalf("JSON mismatch: got %+v, want %+v", gotJSON, arg)
	}

	decoded, err := (RoutingInfoForSmArg{}).Unmarshal(10, nil, bytes.NewBuffer(arg.MarshalParam()))
	if err != nil {
		t.Fatal(err)
	}
	got := decoded.(RoutingInfoForSmArg)
	if got.MSISDN.String() != arg.MSISDN.String() ||
		got.CenterAddr.String() != arg.CenterAddr.String() ||
		got.SMRPPRI != arg.SMRPPRI ||
		got.SupportGPRS != arg.SupportGPRS ||
		got.SMRPMTI != arg.SMRPMTI ||
		!bytes.Equal(got.SMRPSMEA, arg.SMRPSMEA) {
		t.Fatalf("binary mismatch: got %+v, want %+v", got, arg)
	}
}

func TestRoutingInfoForSmResJSONAndBinary(t *testing.T) {
	address := testAddress("819011110001")
	res := RoutingInfoForSmRes{
		InvokeID: 11,
		IMSI:     testIMSI(),
		LocationInfo: LocationInfoWithLMSI{
			NodeNumber: NodeNumber{Address: address, IsGPRS: true},
			LMSI:       testLMSI(),
		},
		MWD: true,
	}

	data, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	component, err := (RoutingInfoForSmRes{}).NewFromJSON(data, 11)
	if err != nil {
		t.Fatal(err)
	}
	gotJSON := component.(RoutingInfoForSmRes)
	if gotJSON.IMSI != res.IMSI ||
		gotJSON.LocationInfo.NodeNumber.Address.String() != address.String() {
		t.Fatalf("JSON mismatch: got %+v, want %+v", gotJSON, res)
	}

	decoded, err := (RoutingInfoForSmRes{}).Unmarshal(11, bytes.NewBuffer(res.MarshalParam()))
	if err != nil {
		t.Fatal(err)
	}
	got := decoded.(RoutingInfoForSmRes)
	if got.IMSI != res.IMSI ||
		got.LocationInfo.NodeNumber.Address.String() != address.String() ||
		got.LocationInfo.LMSI.String() != res.LocationInfo.LMSI.String() ||
		got.MWD != res.MWD {
		t.Fatalf("binary mismatch: got %+v, want %+v", got, res)
	}
}

func TestReportSmDeliveryStatusArgJSONAndBinary(t *testing.T) {
	address := testAddress("819011110001")
	arg := ReportSmDeliveryStatusArg{
		InvokeID: 12, MSISDN: address, CenterAddr: address,
		Outcome: SuccessfulTransfer, AbsentDiag: gsmap.TempUnavailable,
		SupportGPRS: true, OutcomeIsGPRS: true,
		AdditionalOutcome: SuccessfulTransfer,
		AdditionalDiag:    gsmap.TempUnavailable,
	}

	data, err := json.Marshal(arg)
	if err != nil {
		t.Fatal(err)
	}
	component, err := (ReportSmDeliveryStatusArg{}).NewFromJSON(data, 12)
	if err != nil {
		t.Fatal(err)
	}
	gotJSON := component.(ReportSmDeliveryStatusArg)
	if gotJSON.MSISDN.String() != address.String() ||
		gotJSON.Outcome != arg.Outcome {
		t.Fatalf("JSON mismatch: got %+v, want %+v", gotJSON, arg)
	}

	decoded, err := (ReportSmDeliveryStatusArg{}).Unmarshal(12, nil, bytes.NewBuffer(arg.MarshalParam()))
	if err != nil {
		t.Fatal(err)
	}
	got := decoded.(ReportSmDeliveryStatusArg)
	if got.MSISDN.String() != arg.MSISDN.String() ||
		got.CenterAddr.String() != arg.CenterAddr.String() ||
		got.Outcome != arg.Outcome ||
		got.SupportGPRS != arg.SupportGPRS ||
		got.OutcomeIsGPRS != arg.OutcomeIsGPRS ||
		got.AdditionalOutcome != arg.AdditionalOutcome {
		t.Fatalf("binary mismatch: got %+v, want %+v", got, arg)
	}
}

func TestReportSmDeliveryStatusResJSONAndBinary(t *testing.T) {
	address := testAddress("819011110001")
	res := ReportSmDeliveryStatusRes{InvokeID: 13, MSISDN: address}

	data, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	component, err := (ReportSmDeliveryStatusRes{}).NewFromJSON(data, 13)
	if err != nil {
		t.Fatal(err)
	}
	gotJSON := component.(ReportSmDeliveryStatusRes)
	if gotJSON.MSISDN.String() != address.String() {
		t.Fatalf("JSON mismatch: got %+v, want %+v", gotJSON, res)
	}

	decoded, err := (ReportSmDeliveryStatusRes{}).Unmarshal(13, bytes.NewBuffer(res.MarshalParam()))
	if err != nil {
		t.Fatal(err)
	}
	got := decoded.(ReportSmDeliveryStatusRes)
	if got.MSISDN.String() != address.String() {
		t.Fatalf("binary mismatch: got %+v, want %+v", got, res)
	}
}

func TestInformAndAlertStructuresJSONAndBinary(t *testing.T) {
	address := testAddress("819011110001")

	inform := InformServiceCentreArg{
		InvokeID: 14,
		MSISDN:   address,
		MWStatus: MWStatus(0xf0),
	}
	data, err := json.Marshal(inform)
	if err != nil {
		t.Fatal(err)
	}
	component, err := (InformServiceCentreArg{}).NewFromJSON(data, 14)
	if err != nil {
		t.Fatal(err)
	}
	gotJSON := component.(InformServiceCentreArg)
	if gotJSON.MSISDN.String() != address.String() {
		t.Fatalf("InformServiceCentreArg JSON mismatch: got %+v", gotJSON)
	}
	decoded, err := (InformServiceCentreArg{}).Unmarshal(14, nil, bytes.NewBuffer(inform.MarshalParam()))
	if err != nil {
		t.Fatal(err)
	}
	gotInform := decoded.(InformServiceCentreArg)
	if gotInform.MSISDN.String() != address.String() ||
		gotInform.MWStatus&0xf0 != inform.MWStatus&0xf0 {
		t.Fatalf("InformServiceCentreArg binary mismatch: got %+v, want %+v", gotInform, inform)
	}

	withoutResult := AlertServiceCentreWithoutResult{
		InvokeID: 15, MSISDN: address, CenterAddr: address,
	}
	data, err = json.Marshal(withoutResult)
	if err != nil {
		t.Fatal(err)
	}
	component, err = (AlertServiceCentreWithoutResult{}).NewFromJSON(data, 15)
	if err != nil {
		t.Fatal(err)
	}
	gotWithout := component.(AlertServiceCentreWithoutResult)
	if gotWithout.MSISDN.String() != address.String() {
		t.Fatalf("AlertServiceCentreWithoutResult JSON mismatch: got %+v", gotWithout)
	}
	decodedInvoke, err := (AlertServiceCentreWithoutResult{}).Unmarshal(15, nil, bytes.NewBuffer(withoutResult.MarshalParam()))
	if err != nil {
		t.Fatal(err)
	}
	gotWithout = decodedInvoke.(AlertServiceCentreWithoutResult)
	if gotWithout.MSISDN.String() != address.String() ||
		gotWithout.CenterAddr.String() != address.String() {
		t.Fatalf("AlertServiceCentreWithoutResult binary mismatch: got %+v", gotWithout)
	}

	alert := AlertServiceCentreArg{
		InvokeID: 16, MSISDN: address, CenterAddr: address,
	}
	data, err = json.Marshal(alert)
	if err != nil {
		t.Fatal(err)
	}
	component, err = (AlertServiceCentreArg{}).NewFromJSON(data, 16)
	if err != nil {
		t.Fatal(err)
	}
	gotAlert := component.(AlertServiceCentreArg)
	if gotAlert.MSISDN.String() != address.String() {
		t.Fatalf("AlertServiceCentreArg JSON mismatch: got %+v", gotAlert)
	}
	decodedInvoke, err = (AlertServiceCentreArg{}).Unmarshal(16, nil, bytes.NewBuffer(alert.MarshalParam()))
	if err != nil {
		t.Fatal(err)
	}
	gotAlert = decodedInvoke.(AlertServiceCentreArg)
	if gotAlert.MSISDN.String() != address.String() ||
		gotAlert.CenterAddr.String() != address.String() {
		t.Fatalf("AlertServiceCentreArg binary mismatch: got %+v", gotAlert)
	}
}

func TestMessageWaitingListFullJSONAndBinary(t *testing.T) {
	errType := MessageWaitingListFull{InvokeID: 17}

	data, err := json.Marshal(errType)
	if err != nil {
		t.Fatal(err)
	}
	component, err := (MessageWaitingListFull{}).NewFromJSON(data, 17)
	if err != nil {
		t.Fatal(err)
	}
	gotJSON := component.(MessageWaitingListFull)
	if gotJSON.InvokeID != 17 {
		t.Fatalf("JSON mismatch: got %+v", gotJSON)
	}

	decoded, err := (MessageWaitingListFull{}).Unmarshal(17, bytes.NewBuffer(errType.MarshalParam()))
	if err != nil {
		t.Fatal(err)
	}
	got := decoded.(MessageWaitingListFull)
	if got.InvokeID != 17 {
		t.Fatalf("binary mismatch: got %+v", got)
	}
}
