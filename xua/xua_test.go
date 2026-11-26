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
