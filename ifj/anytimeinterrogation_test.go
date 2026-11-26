package ifj_test

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/fkgi/gsmap"
	"github.com/fkgi/gsmap/ifj"
	"github.com/fkgi/teldata"
)

func TestAnyTimeInterrogationArgJSONAndASN1(t *testing.T) {
	imsi, err := teldata.ParseIMSI("123456789012345")
	if err != nil {
		t.Fatal(err)
	}
	arg := ifj.AnyTimeInterrogationArg{
		InvokeID:           7,
		SubscriberIdentity: ifj.SubscriberIdentity{IMSI: imsi},
		RequestedInfo:      ifj.IMSIAndAdditionalInfoAndAdditionalSubscription,
	}

	encoded, err := json.Marshal(arg)
	if err != nil {
		t.Fatal(err)
	}

	var decoded ifj.AnyTimeInterrogationArg
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.SubscriberIdentity.IMSI != imsi {
		t.Fatalf("unexpected IMSI: %s", decoded.SubscriberIdentity.IMSI)
	}

	buf := bytes.NewBuffer(arg.MarshalParam())
	component, err := (ifj.AnyTimeInterrogationArg{}).Unmarshal(7, nil, buf)
	if err != nil {
		t.Fatal(err)
	}
	got := component.(ifj.AnyTimeInterrogationArg)
	if got.SubscriberIdentity.IMSI != imsi {
		t.Fatalf("unexpected ASN.1 IMSI: %s", got.SubscriberIdentity.IMSI)
	}
	if got.RequestedInfo != ifj.IMSIAndAdditionalInfoAndAdditionalSubscription {
		t.Fatalf("unexpected requested info: %d", got.RequestedInfo)
	}
}

func TestAnyTimeInterrogationResASN1(t *testing.T) {
	state := ifj.SubscriberStateCamelBusy
	res := ifj.AnyTimeInterrogationRes{
		InvokeID: 3,
		SubscriberInfo: ifj.SubscriberInfo{
			SubscriberState: &state,
		},
	}

	buf := bytes.NewBuffer(res.MarshalParam())
	component, err := (ifj.AnyTimeInterrogationRes{}).Unmarshal(3, buf)
	if err != nil {
		t.Fatal(err)
	}
	got := component.(ifj.AnyTimeInterrogationRes)
	if got.SubscriberInfo.SubscriberState == nil ||
		*got.SubscriberInfo.SubscriberState != ifj.SubscriberStateCamelBusy {
		t.Fatal("subscriber state was not preserved")
	}

	if gsmap.ArgMap[71].Code() != 71 {
		t.Fatal("AnyTimeInterrogation argument was not registered")
	}
}
