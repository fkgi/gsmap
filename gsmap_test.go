package gsmap_test

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/fkgi/gsmap"
	"github.com/fkgi/teldata"
)

func TestAddressStringTLVRoundTrip(t *testing.T) {
	address := gsmap.AddressString{
		NatureOfAddress: teldata.International,
		NumberingPlan:   teldata.ISDNTelephony,
	}
	address.Digits, _ = teldata.ParseTBCD("819011110001")

	buf := new(bytes.Buffer)
	gsmap.WriteTLV(buf, 0x81, address.Bytes())
	tag, value, err := gsmap.ReadTLV(buf, 0x81)
	if err != nil {
		t.Fatal(err)
	}
	if tag != 0x81 {
		t.Fatalf("unexpected tag: %#x", tag)
	}
	got, err := gsmap.DecodeAddressString(value)
	if err != nil {
		t.Fatal(err)
	}
	if got.String() != address.String() {
		t.Fatalf("round trip mismatch: got %q, want %q", got, address)
	}
}

func TestAddressStringJSONRoundTrip(t *testing.T) {
	address := gsmap.AddressString{
		NatureOfAddress: teldata.International,
		NumberingPlan:   teldata.ISDNTelephony,
	}
	address.Digits, _ = teldata.ParseTBCD("0987")

	data, err := json.Marshal(address)
	if err != nil {
		t.Fatal(err)
	}
	var got gsmap.AddressString
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if got.String() != address.String() {
		t.Fatalf("round trip mismatch: got %q, want %q", got, address)
	}
}

func TestOctetStringAndExtension(t *testing.T) {
	octets := gsmap.OctetString{0x01, 0x02, 0x03}
	data, err := json.Marshal(octets)
	if err != nil {
		t.Fatal(err)
	}
	var got gsmap.OctetString
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, octets) {
		t.Fatalf("octets mismatch: got %v, want %v", got, octets)
	}
	if _, err := gsmap.UnmarshalExtension([]byte{0x30, 0x00}); err != nil {
		t.Fatal(err)
	}
}
