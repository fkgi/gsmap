package ife

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/fkgi/gsmap"
	"github.com/fkgi/teldata"
)

func testIFEAddress(t *testing.T, digits string) gsmap.AddressString {
	t.Helper()
	address := gsmap.AddressString{
		NatureOfAddress: teldata.International,
		NumberingPlan:   teldata.ISDNTelephony,
	}
	var err error
	address.Digits, err = teldata.ParseTBCD(digits)
	if err != nil {
		t.Fatal(err)
	}
	return address
}

func testIFEIMSI(t *testing.T) teldata.IMSI {
	t.Helper()
	imsi, err := teldata.ParseIMSI("123456789012345")
	if err != nil {
		t.Fatal(err)
	}
	return imsi
}

func testIFELMSI(t *testing.T) teldata.LMSI {
	t.Helper()
	lmsi, err := teldata.DecodeLMSI([]byte{0x12, 0x34, 0x56, 0x78})
	if err != nil {
		t.Fatal(err)
	}
	return lmsi
}

func roundTripJSON[T any](t *testing.T, value T) T {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	var got T
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("JSON unmarshal failed for %T (%s): %v", value, data, err)
	}
	return got
}

func roundTripArgument[T gsmap.Invoke](t *testing.T, value T, id int8) T {
	t.Helper()
	decoded, err := value.Unmarshal(id, nil, bytes.NewBuffer(value.MarshalParam()))
	if err != nil {
		t.Fatalf("binary unmarshal failed for %T: %v", value, err)
	}
	got, ok := decoded.(T)
	if !ok {
		t.Fatalf("unexpected decoded type: %T", decoded)
	}
	return got
}

func roundTripResult[T gsmap.ReturnResultLast](t *testing.T, value T, id int8) T {
	t.Helper()
	decoded, err := value.Unmarshal(id, bytes.NewBuffer(value.MarshalParam()))
	if err != nil {
		t.Fatalf("binary unmarshal failed for %T: %v", value, err)
	}
	got, ok := decoded.(T)
	if !ok {
		t.Fatalf("unexpected decoded type: %T", decoded)
	}
	return got
}

func roundTripError[T gsmap.ReturnError](t *testing.T, value T, id int8) T {
	t.Helper()
	decoded, err := value.Unmarshal(id, bytes.NewBuffer(value.MarshalParam()))
	if err != nil {
		t.Fatalf("binary unmarshal failed for %T: %v", value, err)
	}
	got, ok := decoded.(T)
	if !ok {
		t.Fatalf("unexpected decoded type: %T", decoded)
	}
	return got
}

func TestRpAddressJSONAndBinaryRoundTrips(t *testing.T) {
	address := testIFEAddress(t, "819011110001")
	values := []struct {
		name  string
		value RpAddr
	}{
		{"IMSI", RpIMSI{IMSI: testIFEIMSI(t)}},
		{"LMSI", RpLMSI{LMSI: testIFELMSI(t)}},
		{"MSISDN", RpMSISDN{MSISDN: address}},
		{"RoamingNumber", RpRoamingNumber{RoamingNum: address}},
		{"ServiceCentreAddress", RpSCAddress{SCAddr: address}},
	}

	for _, tt := range values {
		t.Run(tt.name, func(t *testing.T) {
			data, err := json.Marshal(tt.value)
			if err != nil {
				t.Fatal(err)
			}
			var encodedAddress rpAddrJSON
			if err := json.Unmarshal(data, &encodedAddress); err != nil {
				t.Fatalf("JSON decode failed for %T: %v", tt.value, err)
			}
			gotJSON := encodedAddress.getRpAddr()
			if !reflect.DeepEqual(gotJSON, tt.value) {
				t.Fatalf("JSON round trip mismatch: got %#v, want %#v", gotJSON, tt.value)
			}

			buf := new(bytes.Buffer)
			marshalRPAddr(tt.value, buf)
			got, err := unmarshalRPAddr(buf)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tt.value) {
				t.Fatalf("binary round trip mismatch: got %#v, want %#v", got, tt.value)
			}
		})
	}
}

func TestMTForwardSMArgJSONAndBinaryRoundTrip(t *testing.T) {
	value := MTForwardSMArg{
		InvokeID: 21,
		SMRPDA:   RpIMSI{IMSI: testIFEIMSI(t)},
		SMRPOA:   RpSCAddress{SCAddr: testIFEAddress(t, "0987")},
		SMRPUI:   gsmap.OctetString{0x01, 0x23, 0x45},
		MMS:      true,
	}
	if got := roundTripJSON(t, value); !reflect.DeepEqual(got, value) {
		t.Fatalf("JSON round trip mismatch: got %#v, want %#v", got, value)
	}
	jsonData, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	decodedJSON, err := (MTForwardSMArg{}).NewFromJSON(jsonData, value.InvokeID)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(decodedJSON, value) {
		t.Fatalf("NewFromJSON mismatch: got %#v, want %#v", decodedJSON, value)
	}
	got := roundTripArgument(t, value, value.InvokeID)
	if got.InvokeID != value.InvokeID ||
		got.SMRPDA.(RpIMSI).IMSI != value.SMRPDA.(RpIMSI).IMSI ||
		got.SMRPOA.(RpSCAddress).SCAddr.String() != value.SMRPOA.(RpSCAddress).SCAddr.String() ||
		!bytes.Equal(got.SMRPUI, value.SMRPUI) || got.MMS != value.MMS {
		t.Fatalf("binary round trip mismatch: got %#v, want %#v", got, value)
	}
}

func TestMOForwardSMArgJSONAndBinaryRoundTrip(t *testing.T) {
	address := testIFEAddress(t, "819011110001")
	value := MOForwardSMArg{
		InvokeID: 22,
		SMRPDA:   RpSCAddress{SCAddr: testIFEAddress(t, "0987")},
		SMRPOA:   RpMSISDN{MSISDN: address},
		SMRPUI:   gsmap.OctetString{0x10, 0x20},
		MMS:      true,
		IMSI:     testIFEIMSI(t),
	}
	if got := roundTripJSON(t, value); !reflect.DeepEqual(got, value) {
		t.Fatalf("JSON round trip mismatch: got %#v, want %#v", got, value)
	}
	jsonData, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	decodedJSON, err := (MOForwardSMArg{}).NewFromJSON(jsonData, value.InvokeID)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(decodedJSON, value) {
		t.Fatalf("NewFromJSON mismatch: got %#v, want %#v", decodedJSON, value)
	}
	got := roundTripArgument(t, value, value.InvokeID)
	if got.InvokeID != value.InvokeID ||
		got.SMRPDA.(RpSCAddress).SCAddr.String() != value.SMRPDA.(RpSCAddress).SCAddr.String() ||
		got.SMRPOA.(RpMSISDN).MSISDN.String() != value.SMRPOA.(RpMSISDN).MSISDN.String() ||
		!bytes.Equal(got.SMRPUI, value.SMRPUI) || got.MMS != value.MMS ||
		got.IMSI != value.IMSI {
		t.Fatalf("binary round trip mismatch: got %#v, want %#v", got, value)
	}
}

func TestForwardSMResultsJSONAndBinaryRoundTrips(t *testing.T) {
	values := []struct {
		name  string
		value gsmap.ReturnResultLast
	}{
		{"MTForwardSMRes", MTForwardSMRes{
			InvokeID: 23, SMRPUI: gsmap.OctetString{0x01, 0x02},
		}},
		{"MOForwardSMRes", MOForwardSMRes{
			InvokeID: 24, SMRPUI: gsmap.OctetString{0x03, 0x04},
		}},
	}
	for _, tt := range values {
		t.Run(tt.name, func(t *testing.T) {
			switch value := tt.value.(type) {
			case MTForwardSMRes:
				if got := roundTripJSON(t, value); !reflect.DeepEqual(got, value) {
					t.Fatalf("JSON mismatch: got %#v, want %#v", got, value)
				}
				jsonData, err := json.Marshal(value)
				if err != nil {
					t.Fatal(err)
				}
				decodedJSON, err := (MTForwardSMRes{}).NewFromJSON(jsonData, value.InvokeID)
				if err != nil || !reflect.DeepEqual(decodedJSON, value) {
					t.Fatalf("NewFromJSON mismatch: got %#v, err=%v, want %#v", decodedJSON, err, value)
				}
				got := roundTripResult(t, value, value.InvokeID)
				if got.InvokeID != value.InvokeID || !bytes.Equal(got.SMRPUI, value.SMRPUI) {
					t.Fatalf("binary mismatch: got %#v, want %#v", got, value)
				}
			case MOForwardSMRes:
				if got := roundTripJSON(t, value); !reflect.DeepEqual(got, value) {
					t.Fatalf("JSON mismatch: got %#v, want %#v", got, value)
				}
				jsonData, err := json.Marshal(value)
				if err != nil {
					t.Fatal(err)
				}
				decodedJSON, err := (MOForwardSMRes{}).NewFromJSON(jsonData, value.InvokeID)
				if err != nil || !reflect.DeepEqual(decodedJSON, value) {
					t.Fatalf("NewFromJSON mismatch: got %#v, err=%v, want %#v", decodedJSON, err, value)
				}
				got := roundTripResult(t, value, value.InvokeID)
				if got.InvokeID != value.InvokeID || !bytes.Equal(got.SMRPUI, value.SMRPUI) {
					t.Fatalf("binary mismatch: got %#v, want %#v", got, value)
				}
			}
		})
	}
}

func TestDeliveryFailureCauseJSONAndBinaryRoundTrips(t *testing.T) {
	values := []DeliveryFailureCause{
		MemoryCapacityExceeded,
		EquipmentProtocolError,
		EquipmentNotSM_Equipped,
		UnknownServiceCentre,
		SC_Congestion,
		InvalidSME_Address,
		SubscriberNotSC_Subscriber,
	}
	for _, value := range values {
		data, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		var gotJSON DeliveryFailureCause
		if err := json.Unmarshal(data, &gotJSON); err != nil {
			t.Fatalf("JSON unmarshal %s: %v", value, err)
		}
		if gotJSON != value {
			t.Errorf("JSON mismatch: got %s, want %s", gotJSON, value)
		}

		var gotBinary DeliveryFailureCause
		if err := gotBinary.unmarshal(value.marshal()); err != nil {
			t.Fatalf("binary unmarshal %s: %v", value, err)
		}
		if gotBinary != value {
			t.Errorf("binary mismatch: got %s, want %s", gotBinary, value)
		}
	}
}

func TestErrorStructuresJSONAndBinaryRoundTrips(t *testing.T) {
	t.Run("SubscriberBusyForMT_SMS", func(t *testing.T) {
		value := SubscriberBusyForMT_SMS{
			InvokeID: 25, GprsConnectionSuspended: true,
		}
		if got := roundTripJSON(t, value); !reflect.DeepEqual(got, value) {
			t.Fatalf("JSON mismatch: got %#v, want %#v", got, value)
		}
		data, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		decodedJSON, err := (SubscriberBusyForMT_SMS{}).NewFromJSON(data, value.InvokeID)
		if err != nil || !reflect.DeepEqual(decodedJSON, value) {
			t.Fatalf("NewFromJSON mismatch: got %#v, err=%v, want %#v", decodedJSON, err, value)
		}
		got := roundTripError(t, value, value.InvokeID)
		if got.InvokeID != value.InvokeID ||
			got.GprsConnectionSuspended != value.GprsConnectionSuspended {
			t.Fatalf("binary mismatch: got %#v, want %#v", got, value)
		}
	})

	t.Run("SM_DeliveryFailureWithDiagnostic", func(t *testing.T) {
		value := SM_DeliveryFailure{
			InvokeID: 26,
			Cause:    SC_Congestion,
			Diag:     gsmap.OctetString{0xaa, 0xbb},
		}
		if got := roundTripJSON(t, value); !reflect.DeepEqual(got, value) {
			t.Fatalf("JSON mismatch: got %#v, want %#v", got, value)
		}
		data, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		decodedJSON, err := (SM_DeliveryFailure{}).NewFromJSON(data, value.InvokeID)
		if err != nil || !reflect.DeepEqual(decodedJSON, value) {
			t.Fatalf("NewFromJSON mismatch: got %#v, err=%v, want %#v", decodedJSON, err, value)
		}
		got := roundTripError(t, value, value.InvokeID)
		if got.InvokeID != value.InvokeID || got.Cause != value.Cause ||
			!bytes.Equal(got.Diag, value.Diag) || got.NotExtensible {
			t.Fatalf("binary mismatch: got %#v, want %#v", got, value)
		}
	})

	t.Run("SM_DeliveryFailureWithoutDiagnosticSequence", func(t *testing.T) {
		value := SM_DeliveryFailure{
			InvokeID:      27,
			NotExtensible: true,
			Cause:         EquipmentProtocolError,
		}
		got := roundTripError(t, value, value.InvokeID)
		if got.InvokeID != value.InvokeID || got.Cause != value.Cause ||
			!got.NotExtensible {
			t.Fatalf("binary mismatch: got %#v, want %#v", got, value)
		}
	})
}
