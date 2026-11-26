package main

import (
	"net/http/httptest"
	"testing"
)

func TestGetContext(t *testing.T) {
	tests := []struct {
		name, version         string
		wantName, wantVersion string
	}{
		{"NetworkLocUp", "v3", "NetworkLocUp", "v3"},
		{"ShortMsgGateway", "v2", "ShortMsgGateway", "v2"},
		{"ShortMsgRelay", "v1", "ShortMsgRelay", "v1"},
		{"ShortMsgMORelay", "v3", "ShortMsgMORelay", "v3"},
		{"ShortMsgMTRelay", "v2", "ShortMsgMTRelay", "v2"},
		{"AnyTimeEnquiry", "v3", "AnyTimeEnquiry", "v3"},
	}
	for _, tt := range tests {
		ctx := getContext(tt.name, tt.version)
		if ctx == 0 {
			t.Errorf("getContext(%q, %q) returned zero", tt.name, tt.version)
			continue
		}
		name, version := getContextName(ctx)
		if name != tt.wantName || version != tt.wantVersion {
			t.Errorf("context round trip = (%q, %q), want (%q, %q)",
				name, version, tt.wantName, tt.wantVersion)
		}
	}
}

func TestGetContextUnsupported(t *testing.T) {
	if ctx := getContext("Unknown", "v1"); ctx != 0 {
		t.Fatalf("unexpected context: %#x", ctx)
	}
	if name, version := getContextName(0); name != "" || version != "" {
		t.Fatalf("unexpected unknown context names: %q, %q", name, version)
	}
}

func TestHTTPErrorShape(t *testing.T) {
	rec := httptest.NewRecorder()
	httpErr("/test", nil, 400, "bad request", "detail", rec)
	if rec.Code != 400 {
		t.Fatalf("unexpected status: %d", rec.Code)
	}
	if rec.Header().Get("Content-Type") == "" {
		t.Fatal("Content-Type header was not set")
	}
}
