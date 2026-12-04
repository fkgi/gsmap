package xua

import (
	"testing"
)

func TestParseSCTPAddr(t *testing.T) {
	addr, err := ParseSCTPAddr("127.0.0.1:2905")
	if err != nil {
		t.Fatal(err)
	}
	if addr.Network() != "sctp" {
		t.Fatalf("unexpected network: %q", addr.Network())
	}
	if addr.Port != 2905 {
		t.Fatalf("unexpected port: %d", addr.Port)
	}
	if len(addr.IP) != 1 || !addr.IP[0].Equal([]byte{127, 0, 0, 1}) {
		t.Fatalf("unexpected IP: %v", addr.IP)
	}
	if addr.String() != "127.0.0.1:2905" {
		t.Fatalf("unexpected address string: %q", addr.String())
	}
}

func TestParseSCTPAddrInvalid(t *testing.T) {
	if _, err := ParseSCTPAddr("not-an-ip:2905"); err == nil {
		t.Fatal("expected invalid IP address error")
	}
	if _, err := ParseSCTPAddr("127.0.0.1:70000"); err == nil {
		t.Fatal("expected invalid port error")
	}
}

func TestSCCPAddrMarshal(t *testing.T) {
	addr := SCCPAddr{PointCode: 1234, SubsystemNumber: 6}
	data := addr.marshalSCCP()
	if len(data) == 0 {
		t.Fatal("SCCP address encoding is empty")
	}
}

func TestDefaultSCTPPort(t *testing.T) {
	addr, err := ParseSCTPAddr("127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	if addr.Port != 2905 {
		t.Fatalf("default port mismatch: got %d", addr.Port)
	}
}

func TestXUDTRoundTrip(t *testing.T) {
	cdpa := SCCPAddr{PointCode: 1234, SubsystemNumber: 6}
	cgpa := SCCPAddr{PointCode: 5678, SubsystemNumber: 7}
	want := UnitData{
		ReturnOnError: true,
		ProtocolClass: 1,
		HopCounter:    15,
		CdPA:          cdpa,
		CgPA:          cgpa,
		Data:          []byte{0x62, 0x03},
	}

	data := want.marshal()
	if len(data) < 4 {
		t.Fatal("XUDT encoding is too short")
	}
	if data[0] != 0x11 {
		t.Fatalf("unexpected XUDT message type: %#x", data[0])
	}
	if data[3] != 7 {
		t.Fatalf("invalid called party pointer: got %d, want 7", data[3])
	}

	var got UnitData
	if err := got.unmarshal(data); err != nil {
		t.Fatalf("XUDT unmarshal failed: %v", err)
	}
	if got.HopCounter != want.HopCounter ||
		got.ReturnOnError != want.ReturnOnError ||
		got.ProtocolClass != want.ProtocolClass ||
		got.CdPA.PointCode != want.CdPA.PointCode ||
		got.CdPA.SubsystemNumber.Uint() != want.CdPA.SubsystemNumber.Uint() ||
		got.CgPA.PointCode != want.CgPA.PointCode ||
		got.CgPA.SubsystemNumber.Uint() != want.CgPA.SubsystemNumber.Uint() ||
		string(got.Data) != string(want.Data) {
		t.Fatalf("XUDT mismatch: got=%+v want=%+v", got, want)
	}
}
