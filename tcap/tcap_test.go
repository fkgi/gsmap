package tcap

import (
	"bytes"
	"testing"

	"github.com/fkgi/gsmap"
)

func TestTcBeginRoundTrip(t *testing.T) {
	begin := TcBegin{
		otid:     0x1234,
		dialogue: &AARQ{Context: gsmap.AppContext(0x0004000001001d03)},
	}
	data := begin.marshalTc()

	buf := bytes.NewBuffer(data)
	tag, value, err := gsmap.ReadTLV(buf, 0x62)
	if err != nil {
		t.Fatal(err)
	}
	if tag != 0x62 {
		t.Fatalf("unexpected tag: %#x", tag)
	}
	got, err := unmarshalTcBegin(value)
	if err != nil {
		t.Fatal(err)
	}
	if got.otid != begin.otid {
		t.Fatalf("transaction ID mismatch: got %#x, want %#x", got.otid, begin.otid)
	}
	aarq, ok := got.dialogue.(*AARQ)
	if !ok {
		t.Fatalf("unexpected dialogue type: %T", got.dialogue)
	}
	if aarq.Context != begin.dialogue.(*AARQ).Context {
		t.Fatalf("context mismatch: got %#x, want %#x",
			aarq.Context, begin.dialogue.(*AARQ).Context)
	}
}

func TestTcEndRoundTrip(t *testing.T) {
	end := TcEnd{dtid: 0x5678}
	data := end.marshalTc()
	buf := bytes.NewBuffer(data)
	_, value, err := gsmap.ReadTLV(buf, 0x64)
	if err != nil {
		t.Fatal(err)
	}
	got, err := unmarshalTcEnd(value)
	if err != nil {
		t.Fatal(err)
	}
	if got.dtid != end.dtid {
		t.Fatalf("destination transaction ID mismatch: got %#x, want %#x", got.dtid, end.dtid)
	}
}

func TestTcAbortCause(t *testing.T) {
	abort := TcAbort{dtid: 0x5678, pCause: TcUnrecognizedMessageType}
	data := abort.marshalTc()
	buf := bytes.NewBuffer(data)
	_, value, err := gsmap.ReadTLV(buf, 0x67)
	if err != nil {
		t.Fatal(err)
	}
	got, err := unmarshalTcAbort(value)
	if err != nil {
		t.Fatal(err)
	}
	cause, dialogue := got.Cause()
	if cause != TcUnrecognizedMessageType || dialogue != nil {
		t.Fatalf("unexpected abort cause: %s, dialogue=%v", cause, dialogue)
	}
}
