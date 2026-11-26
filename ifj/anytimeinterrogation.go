package ifj

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/fkgi/gsmap"
	"github.com/fkgi/teldata"
)

/*
anyTimeInterrogation  OPERATION ::= {	--Timer m
	ARGUMENT
		AnyTimeInterrogationArg
	RESULT
		AnyTimeInterrogationRes
	ERRORS {
		systemFailure       |
		ati-NotAllowed      |
		dataMissing         |
		unexpectedDataValue |
		unknownSubscriber}
	CODE	local:71 }
*/

/*
AnyTimeInterrogationArg ::= SEQUENCE {
	subscriberIdentity	[0] SubscriberIdentity,
	requestedInfo	    [1] RequestedInfo,
	gsmSCF-Address      [3] ISDN-AddressString,
	extensionContainer  [2] ExtensionContainer  OPTIONAL,
	...}
*/

/*
SubscriberIdentity ::= CHOICE {
	imsi	[0] IMSI,
	msisdn	[1] ISDN-AddressString
	}
*/

/*
RequestedInfo ::= ENUMERATED {
	anchorMSC-AddressAndASCI-CallReference         (0),
	imsiAndAdditionalInfoAndAdditionalSubscription (1),
	... }
--	exception handling:
--	an unrecognized value shall be rejected by the receiver with a return error cause of
--	unexpected data value
*/

/*
AnyTimeInterrogationRes ::= SEQUENCE {
	subscriberInfo	    SubscriberInfo,
	extensionContainer	ExtensionContainer	OPTIONAL,
	...}
*/

/*
SubscriberInfo ::= SEQUENCE {
	locationInformation	[0] LocationInformation OPTIONAL,
	subscriberState     [1] SubscriberState     OPTIONAL,
	extensionContainer  [2] ExtensionContainer  OPTIONAL,
	^^^ R99 ^^^
	... ,
	locationInformationGPRS [3] LocationInformationGPRS OPTIONAL,
	ps-SubscriberState      [4] PS-SubscriberState      OPTIONAL,
	imei                    [5] IMEI                    OPTIONAL,
	ms-Classmark2           [6] MS-Classmark2           OPTIONAL,
	gprs-MS-Class           [7] GPRSMSClass             OPTIONAL,
	mnpInfoRes              [8] MNPInfoRes              OPTIONAL,
	imsVoiceOverPS-SessionsIndication  [9] IMS-VoiceOverPS-SessionsInd OPTIONAL,
	lastUE-ActivityTime     [10] Time                   OPTIONAL,
	lastRAT-Type            [11] Used-RAT-Type          OPTIONAL,
	eps-SubscriberState     [12] PS-SubscriberState     OPTIONAL,
	locationInformationEPS  [13] LocationInformationEPS OPTIONAL,
	timeZone                [14] TimeZone               OPTIONAL,
	daylightSavingTime      [15] DaylightSavingTime     OPTIONAL,
	locationInformation5GS  [16] LocationInformation5GS OPTIONAL }

--	If the HLR receives locationInformation, subscriberState or ms-Classmark2 from an SGSN or
--	MME (via an IWF), it shall discard them.
--	If the HLR receives locationInformationGPRS, ps-SubscriberState, gprs-MS-Class or
--	locationInformationEPS (outside the locationInformation IE) from a VLR, it shall
--	discard them.
--	If the HLR receives parameters which it has not requested, it shall discard them.
--	The locationInformation5GS IE should be absent if UE did not access via 5GS and IM-SSF.
*/

/*
LocationInformation ::= SEQUENCE {
	ageOfLocationInformation	AgeOfLocationInformation	OPTIONAL,
	geographicalInformation	[0] GeographicalInformation	OPTIONAL,
	vlr-number	[1] ISDN-AddressString	OPTIONAL,
	locationNumber	[2] LocationNumber	OPTIONAL,
	cellGlobalIdOrServiceAreaIdOrLAI	[3] CellGlobalIdOrServiceAreaIdOrLAI	OPTIONAL,
	extensionContainer	[4] ExtensionContainer	OPTIONAL,
	... ,
	selectedLSA-Id	[5] LSAIdentity	OPTIONAL,
	msc-Number	[6] ISDN-AddressString	OPTIONAL,
	geodeticInformation	[7] GeodeticInformation	OPTIONAL,
	currentLocationRetrieved	[8] NULL	OPTIONAL,
	sai-Present	[9] NULL	OPTIONAL,
	locationInformationEPS	[10] LocationInformationEPS	OPTIONAL,
	userCSGInformation	[11] UserCSGInformation	OPTIONAL }
-- sai-Present indicates that the cellGlobalIdOrServiceAreaIdOrLAI parameter contains
-- a Service Area Identity.
-- currentLocationRetrieved shall be present
-- if the location information were retrieved after a successfull paging.
-- if the locationinformationEPS IE is present then the cellGlobalIdOrServiceAreaIdOrLAI IE,
-- the ageOfLocationInformation IE, the geographicalInformation IE, the geodeticInformation IE
-- and the currentLocationRetrieved IE (outside the locationInformationEPS IE) shall be
-- absent. As an exception, both the cellGlobalIdOrServiceAreaIdOrLAI IE including an LAI and
-- the locationinformationEPS IE may be present in a MAP-NOTE-MM-EVENT.
-- UserCSGInformation contains the CSG ID, Access mode, and the CSG Membership Indication in
-- the case the Access mode is Hybrid Mode.
-- The locationInformationEPS IE should be absent if locationInformationEPS-Supported was not
-- received in the RequestedInfo IE.
*/

/*
ati-NotAllowed  ERROR ::= {
	PARAMETER
	ATI-NotAllowedParam
	-- optional
	CODE	local:49 }
*/

func init() {
	a := AnyTimeInterrogationArg{}
	gsmap.ArgMap[a.Code()] = a
	gsmap.NameMap[a.Name()] = a

	r := AnyTimeInterrogationRes{}
	gsmap.ResMap[r.Code()] = r
	gsmap.NameMap[r.Name()] = r
}

type SubscriberIdentity struct {
	IMSI   teldata.IMSI         `json:"imsi,omitempty"`
	MSISDN *gsmap.AddressString `json:"msisdn,omitempty"`
}

func (s SubscriberIdentity) String() string {
	if !s.IMSI.IsEmpty() {
		return "IMSI: " + s.IMSI.String()
	}
	if s.MSISDN != nil {
		return "MSISDN: " + s.MSISDN.String()
	}
	return ""
}

func (s SubscriberIdentity) marshal() []byte {
	buf := new(bytes.Buffer)
	if !s.IMSI.IsEmpty() {
		gsmap.WriteTLV(buf, 0x80, s.IMSI.Bytes())
	} else if s.MSISDN != nil {
		gsmap.WriteTLV(buf, 0x81, s.MSISDN.Bytes())
	}
	return buf.Bytes()
}

func (s *SubscriberIdentity) unmarshal(buf *bytes.Buffer) error {
	t, v, e := gsmap.ReadTLV(buf, 0x00)
	if e != nil {
		return e
	}
	switch t {
	case 0x80:
		s.IMSI, e = teldata.DecodeIMSI(v)
	case 0x81:
		a, d := gsmap.DecodeAddressString(v)
		if d != nil {
			e = d
		} else {
			s.MSISDN = &a
		}
	default:
		e = gsmap.UnexpectedTag([]byte{0x80, 0x81}, t)
	}
	return e
}

type RequestedInfo byte

const (
	AnchorMSCAddressAndASCICallReference RequestedInfo = iota
	IMSIAndAdditionalInfoAndAdditionalSubscription
)

const (
	AnchorMSCAddressAndASICallReference = AnchorMSCAddressAndASCICallReference
)

func (r RequestedInfo) String() string {
	switch r {
	case AnchorMSCAddressAndASCICallReference:
		return "anchorMSC-AddressAndASCI-CallReference"
	case IMSIAndAdditionalInfoAndAdditionalSubscription:
		return "imsiAndAdditionalInfoAndAdditionalSubscription"
	default:
		return ""
	}
}

func (r RequestedInfo) MarshalJSON() ([]byte, error) {
	return json.Marshal(r.String())
}

func (r *RequestedInfo) UnmarshalJSON(b []byte) error {
	var s string
	if e := json.Unmarshal(b, &s); e != nil {
		return e
	}
	switch s {
	case "anchorMSC-AddressAndASCI-CallReference":
		*r = AnchorMSCAddressAndASCICallReference
	case "imsiAndAdditionalInfoAndAdditionalSubscription":
		*r = IMSIAndAdditionalInfoAndAdditionalSubscription
	default:
		return fmt.Errorf("unexpected RequestedInfo value %q", s)
	}
	return nil
}

func (r RequestedInfo) marshal() []byte {
	switch r {
	case AnchorMSCAddressAndASCICallReference:
		return []byte{0}
	case IMSIAndAdditionalInfoAndAdditionalSubscription:
		return []byte{1}
	default:
		return nil
	}
}

func (r *RequestedInfo) unmarshal(b []byte) error {
	if len(b) != 1 {
		return gsmap.UnexpectedEnumValue(b)
	}
	switch b[0] {
	case 0:
		*r = AnchorMSCAddressAndASCICallReference
	case 1:
		*r = IMSIAndAdditionalInfoAndAdditionalSubscription
	default:
		return gsmap.UnexpectedEnumValue(b)
	}
	return nil
}

type AnyTimeInterrogationArg struct {
	InvokeID int8 `json:"id"`

	SubscriberIdentity SubscriberIdentity  `json:"subscriberIdentity"`
	RequestedInfo      RequestedInfo       `json:"requestedInfo"`
	GSMSCFAddress      gsmap.AddressString `json:"gsmSCF-Address,omitempty"`
}

func (a AnyTimeInterrogationArg) MarshalJSON() ([]byte, error) {
	j := struct {
		InvokeID           int8                 `json:"id"`
		SubscriberIdentity SubscriberIdentity   `json:"subscriberIdentity"`
		RequestedInfo      RequestedInfo        `json:"requestedInfo"`
		GSMSCFAddress      *gsmap.AddressString `json:"gsmSCF-Address,omitempty"`
	}{
		InvokeID:           a.InvokeID,
		SubscriberIdentity: a.SubscriberIdentity,
		RequestedInfo:      a.RequestedInfo,
	}
	if !a.GSMSCFAddress.IsEmpty() {
		j.GSMSCFAddress = &a.GSMSCFAddress
	}
	return json.Marshal(j)
}

func (a *AnyTimeInterrogationArg) UnmarshalJSON(b []byte) error {
	j := struct {
		InvokeID           *int8                `json:"id"`
		SubscriberIdentity SubscriberIdentity   `json:"subscriberIdentity"`
		RequestedInfo      RequestedInfo        `json:"requestedInfo"`
		GSMSCFAddress      *gsmap.AddressString `json:"gsmSCF-Address,omitempty"`
	}{}
	if e := json.Unmarshal(b, &j); e != nil {
		return e
	}
	if j.InvokeID != nil {
		a.InvokeID = *j.InvokeID
	}
	a.SubscriberIdentity = j.SubscriberIdentity
	a.RequestedInfo = j.RequestedInfo
	if j.GSMSCFAddress != nil {
		a.GSMSCFAddress = *j.GSMSCFAddress
	}
	return nil
}

func (a AnyTimeInterrogationArg) String() string {
	buf := new(strings.Builder)
	fmt.Fprintf(buf, "%s (ID=%d)", a.Name(), a.InvokeID)
	fmt.Fprintf(buf, "\n%ssubscriberIdentity: %s", gsmap.LogPrefix, a.SubscriberIdentity)
	fmt.Fprintf(buf, "\n%srequestedInfo: %s", gsmap.LogPrefix, a.RequestedInfo)
	if !a.GSMSCFAddress.IsEmpty() {
		fmt.Fprintf(buf, "\n%sgsmSCF-Address: %s", gsmap.LogPrefix, a.GSMSCFAddress)
	}
	return buf.String()
}

func (a AnyTimeInterrogationArg) GetInvokeID() int8 { return a.InvokeID }
func (AnyTimeInterrogationArg) GetLinkedID() *int8  { return nil }
func (AnyTimeInterrogationArg) Code() byte          { return 71 }
func (AnyTimeInterrogationArg) Name() string        { return "AnyTimeInterrogation-Arg" }
func (AnyTimeInterrogationArg) DefaultContext() gsmap.AppContext {
	return AnyTimeEnquiry3
}

func (a AnyTimeInterrogationArg) NewFromJSON(v []byte, id int8) (gsmap.Component, error) {
	tmp := struct {
		InvokeID *int8 `json:"id"`
		AnyTimeInterrogationArg
	}{}
	if e := json.Unmarshal(v, &tmp); e != nil {
		return tmp.AnyTimeInterrogationArg, e
	}
	c := tmp.AnyTimeInterrogationArg
	if tmp.InvokeID == nil {
		c.InvokeID = id
	} else {
		c.InvokeID = *tmp.InvokeID
	}
	return c, nil
}

func (a AnyTimeInterrogationArg) MarshalParam() []byte {
	buf := new(bytes.Buffer)

	gsmap.WriteTLV(buf, 0xa0, a.SubscriberIdentity.marshal())
	gsmap.WriteTLV(buf, 0x81, a.RequestedInfo.marshal())
	if !a.GSMSCFAddress.IsEmpty() {
		gsmap.WriteTLV(buf, 0x83, a.GSMSCFAddress.Bytes())
	}
	return gsmap.WriteTLV(new(bytes.Buffer), 0x30, buf.Bytes())
}

func (AnyTimeInterrogationArg) Unmarshal(id int8, _ *int8, buf *bytes.Buffer) (gsmap.Invoke, error) {
	a := AnyTimeInterrogationArg{InvokeID: id}
	if _, v, e := gsmap.ReadTLV(buf, 0x30); e != nil {
		return nil, e
	} else {
		buf = bytes.NewBuffer(v)
	}

	if t, v, e := gsmap.ReadTLV(buf, 0xa0); e != nil {
		return nil, e
	} else if t == 0xa0 {
		if e = a.SubscriberIdentity.unmarshal(bytes.NewBuffer(v)); e != nil {
			return nil, e
		}
	}

	t, v, e := gsmap.ReadTLV(buf, 0x81)
	if e != nil {
		return nil, e
	}
	if e = a.RequestedInfo.unmarshal(v); e != nil {
		return nil, e
	}

	t, v, e = gsmap.ReadTLV(buf, 0x00)
	if e == io.EOF {
		return a, nil
	}
	if e != nil {
		return nil, e
	}
	if t == 0x83 {
		a.GSMSCFAddress, e = gsmap.DecodeAddressString(v)
		if e != nil {
			return nil, e
		}
		if t, v, e = gsmap.ReadTLV(buf, 0x00); e == io.EOF {
			return a, nil
		} else if e != nil {
			return nil, e
		}
	}
	if t == 0xa2 {
		if _, e = gsmap.UnmarshalExtension(v); e != nil {
			return nil, e
		}
	}
	return a, nil
}

type LocationInformation struct {
	AgeOfLocationInformation *byte                `json:"ageOfLocationInformation,omitempty"`
	GeographicalInformation  []byte               `json:"geographicalInformation,omitempty"`
	VLRNumber                *gsmap.AddressString `json:"vlr-number,omitempty"`
	LocationNumber           []byte               `json:"locationNumber,omitempty"`
	CellGlobalID             []byte               `json:"cellGlobalIdOrServiceAreaIdOrLAI,omitempty"`
	MSCNumber                *gsmap.AddressString `json:"msc-Number,omitempty"`
	GeodeticInformation      []byte               `json:"geodeticInformation,omitempty"`
	CurrentLocationRetrieved bool                 `json:"currentLocationRetrieved,omitempty"`
	SAIPresent               bool                 `json:"sai-Present,omitempty"`
	LocationInformationEPS   []byte               `json:"locationInformationEPS,omitempty"`
	UserCSGInformation       []byte               `json:"userCSGInformation,omitempty"`
}

func (l LocationInformation) marshal() []byte {
	buf := new(bytes.Buffer)
	if l.AgeOfLocationInformation != nil {
		gsmap.WriteTLV(buf, 0x02, []byte{*l.AgeOfLocationInformation})
	}
	if len(l.GeographicalInformation) != 0 {
		gsmap.WriteTLV(buf, 0x80, l.GeographicalInformation)
	}
	if l.VLRNumber != nil && !l.VLRNumber.IsEmpty() {
		gsmap.WriteTLV(buf, 0x81, l.VLRNumber.Bytes())
	}
	if len(l.LocationNumber) != 0 {
		gsmap.WriteTLV(buf, 0x82, l.LocationNumber)
	}
	if len(l.CellGlobalID) != 0 {
		gsmap.WriteTLV(buf, 0xa3, l.CellGlobalID)
	}
	if l.MSCNumber != nil && !l.MSCNumber.IsEmpty() {
		gsmap.WriteTLV(buf, 0x86, l.MSCNumber.Bytes())
	}
	if len(l.GeodeticInformation) != 0 {
		gsmap.WriteTLV(buf, 0x87, l.GeodeticInformation)
	}
	if l.CurrentLocationRetrieved {
		gsmap.WriteTLV(buf, 0x88, nil)
	}
	if l.SAIPresent {
		gsmap.WriteTLV(buf, 0x89, nil)
	}
	if len(l.LocationInformationEPS) != 0 {
		gsmap.WriteTLV(buf, 0x8a, l.LocationInformationEPS)
	}
	if len(l.UserCSGInformation) != 0 {
		gsmap.WriteTLV(buf, 0x8b, l.UserCSGInformation)
	}
	return buf.Bytes()
}

func (l *LocationInformation) unmarshal(buf *bytes.Buffer) error {
	for buf.Len() != 0 {
		t, v, e := gsmap.ReadTLV(buf, 0x00)
		if e != nil {
			return e
		}
		switch t {
		case 0x02:
			if len(v) == 1 {
				l.AgeOfLocationInformation = &v[0]
			}
		case 0x80:
			l.GeographicalInformation = append([]byte(nil), v...)
		case 0x81:
			a, e := gsmap.DecodeAddressString(v)
			if e != nil {
				return e
			}
			l.VLRNumber = &a
		case 0x82:
			l.LocationNumber = append([]byte(nil), v...)
		case 0xa3:
			l.CellGlobalID = append([]byte(nil), v...)
		case 0x86:
			a, e := gsmap.DecodeAddressString(v)
			if e != nil {
				return e
			}
			l.MSCNumber = &a
		case 0x87:
			l.GeodeticInformation = append([]byte(nil), v...)
		case 0x88:
			l.CurrentLocationRetrieved = true
		case 0x89:
			l.SAIPresent = true
		case 0x8a:
			l.LocationInformationEPS = append([]byte(nil), v...)
		case 0x8b:
			l.UserCSGInformation = append([]byte(nil), v...)
		}
	}
	return nil
}

type SubscriberState byte

const (
	SubscriberStateAssumedIdle SubscriberState = iota
	SubscriberStateCamelBusy
	SubscriberStateNetDetBusy
	SubscriberStateNotProvidedFromVLR
)

func (s SubscriberState) String() string {
	switch s {
	case SubscriberStateAssumedIdle:
		return "assumedIdle"
	case SubscriberStateCamelBusy:
		return "camelBusy"
	case SubscriberStateNetDetBusy:
		return "netDetBusy"
	case SubscriberStateNotProvidedFromVLR:
		return "notProvidedFromVLR"
	default:
		return ""
	}
}

func (s SubscriberState) MarshalJSON() ([]byte, error) { return json.Marshal(s.String()) }

func (s *SubscriberState) UnmarshalJSON(b []byte) error {
	var v string
	if e := json.Unmarshal(b, &v); e != nil {
		return e
	}
	switch v {
	case "assumedIdle":
		*s = SubscriberStateAssumedIdle
	case "camelBusy":
		*s = SubscriberStateCamelBusy
	case "netDetBusy":
		*s = SubscriberStateNetDetBusy
	case "notProvidedFromVLR":
		*s = SubscriberStateNotProvidedFromVLR
	default:
		return fmt.Errorf("unexpected SubscriberState value %q", v)
	}
	return nil
}

type PSSubscriberState byte

const (
	PSSubscriberStateNotProvided PSSubscriberState = iota
	PSSubscriberStateUpdated
	PSSubscriberStateNotUpdated
)

func (s PSSubscriberState) String() string {
	switch s {
	case PSSubscriberStateNotProvided:
		return "notProvided"
	case PSSubscriberStateUpdated:
		return "updated"
	case PSSubscriberStateNotUpdated:
		return "notUpdated"
	default:
		return ""
	}
}

func (s PSSubscriberState) MarshalJSON() ([]byte, error) { return json.Marshal(s.String()) }

func (s *PSSubscriberState) UnmarshalJSON(b []byte) error {
	var v string
	if e := json.Unmarshal(b, &v); e != nil {
		return e
	}
	switch v {
	case "notProvided":
		*s = PSSubscriberStateNotProvided
	case "updated":
		*s = PSSubscriberStateUpdated
	case "notUpdated":
		*s = PSSubscriberStateNotUpdated
	default:
		return fmt.Errorf("unexpected PSSubscriberState value %q", v)
	}
	return nil
}

type SubscriberInfo struct {
	LocationInformation     *LocationInformation `json:"locationInformation,omitempty"`
	SubscriberState         *SubscriberState     `json:"subscriberState,omitempty"`
	LocationInformationGPRS []byte               `json:"locationInformationGPRS,omitempty"`
	PSSubscriberState       *PSSubscriberState   `json:"ps-SubscriberState,omitempty"`
	IMEI                    []byte               `json:"imei,omitempty"`
	MSClassmark2            []byte               `json:"ms-Classmark2,omitempty"`
	GPRSMSClass             []byte               `json:"gprs-MS-Class,omitempty"`
	MNPInfoRes              []byte               `json:"mnpInfoRes,omitempty"`
	LastUEActivityTime      []byte               `json:"lastUE-ActivityTime,omitempty"`
	LastRATType             []byte               `json:"lastRAT-Type,omitempty"`
	EPSSubscriberState      *PSSubscriberState   `json:"eps-SubscriberState,omitempty"`
	LocationInformationEPS  []byte               `json:"locationInformationEPS,omitempty"`
	TimeZone                []byte               `json:"timeZone,omitempty"`
	DaylightSavingTime      []byte               `json:"daylightSavingTime,omitempty"`
	LocationInformation5GS  []byte               `json:"locationInformation5GS,omitempty"`
}

func (s SubscriberInfo) marshal() []byte {
	buf := new(bytes.Buffer)
	if s.LocationInformation != nil {
		gsmap.WriteTLV(buf, 0xa0, s.LocationInformation.marshal())
	}
	if s.SubscriberState != nil {
		gsmap.WriteTLV(buf, 0x81, []byte{byte(*s.SubscriberState)})
	}
	if len(s.LocationInformationGPRS) != 0 {
		gsmap.WriteTLV(buf, 0xa3, s.LocationInformationGPRS)
	}
	if s.PSSubscriberState != nil {
		gsmap.WriteTLV(buf, 0x84, []byte{byte(*s.PSSubscriberState)})
	}
	if len(s.IMEI) != 0 {
		gsmap.WriteTLV(buf, 0x85, s.IMEI)
	}
	if len(s.MSClassmark2) != 0 {
		gsmap.WriteTLV(buf, 0x86, s.MSClassmark2)
	}
	if len(s.GPRSMSClass) != 0 {
		gsmap.WriteTLV(buf, 0x87, s.GPRSMSClass)
	}
	if len(s.MNPInfoRes) != 0 {
		gsmap.WriteTLV(buf, 0xa8, s.MNPInfoRes)
	}
	if len(s.LastUEActivityTime) != 0 {
		gsmap.WriteTLV(buf, 0x89, s.LastUEActivityTime)
	}
	if len(s.LastRATType) != 0 {
		gsmap.WriteTLV(buf, 0x8a, s.LastRATType)
	}
	if s.EPSSubscriberState != nil {
		gsmap.WriteTLV(buf, 0x8c, []byte{byte(*s.EPSSubscriberState)})
	}
	if len(s.LocationInformationEPS) != 0 {
		gsmap.WriteTLV(buf, 0xad, s.LocationInformationEPS)
	}
	if len(s.TimeZone) != 0 {
		gsmap.WriteTLV(buf, 0x8e, s.TimeZone)
	}
	if len(s.DaylightSavingTime) != 0 {
		gsmap.WriteTLV(buf, 0x8f, s.DaylightSavingTime)
	}
	if len(s.LocationInformation5GS) != 0 {
		gsmap.WriteTLV(buf, 0xb0, s.LocationInformation5GS)
	}
	return buf.Bytes()
}

type AnyTimeInterrogationRes struct {
	InvokeID       int8           `json:"id"`
	SubscriberInfo SubscriberInfo `json:"subscriberInfo"`
}

func (r AnyTimeInterrogationRes) String() string {
	buf := new(strings.Builder)
	fmt.Fprintf(buf, "%s (ID=%d)", r.Name(), r.InvokeID)
	if r.SubscriberInfo.SubscriberState != nil {
		fmt.Fprintf(buf, "\n%ssubscriberState: %s", gsmap.LogPrefix, r.SubscriberInfo.SubscriberState)
	}
	return buf.String()
}

func (r AnyTimeInterrogationRes) GetInvokeID() int8 { return r.InvokeID }
func (AnyTimeInterrogationRes) Code() byte          { return 71 }
func (AnyTimeInterrogationRes) Name() string        { return "AnyTimeInterrogation-Res" }

func (r AnyTimeInterrogationRes) NewFromJSON(v []byte, id int8) (gsmap.Component, error) {
	tmp := struct {
		InvokeID *int8 `json:"id"`
		AnyTimeInterrogationRes
	}{}
	if e := json.Unmarshal(v, &tmp); e != nil {
		return tmp.AnyTimeInterrogationRes, e
	}
	c := tmp.AnyTimeInterrogationRes
	if tmp.InvokeID == nil {
		c.InvokeID = id
	} else {
		c.InvokeID = *tmp.InvokeID
	}
	return c, nil
}

func (r AnyTimeInterrogationRes) MarshalParam() []byte {
	buf := new(bytes.Buffer)
	gsmap.WriteTLV(buf, 0x30, r.SubscriberInfo.marshal())
	return gsmap.WriteTLV(new(bytes.Buffer), 0x30, buf.Bytes())
}

func (AnyTimeInterrogationRes) Unmarshal(id int8, buf *bytes.Buffer) (gsmap.ReturnResultLast, error) {
	r := AnyTimeInterrogationRes{InvokeID: id}
	if _, v, e := gsmap.ReadTLV(buf, 0x30); e != nil {
		return nil, e
	} else {
		buf = bytes.NewBuffer(v)
	}
	if _, v, e := gsmap.ReadTLV(buf, 0x30); e != nil {
		return nil, e
	} else {
		buf = bytes.NewBuffer(v)
	}

	for buf.Len() != 0 {
		t, v, e := gsmap.ReadTLV(buf, 0x00)
		if e != nil {
			return nil, e
		}
		switch t {
		case 0xa0:
			r.SubscriberInfo.LocationInformation = &LocationInformation{}
			if e = r.SubscriberInfo.LocationInformation.unmarshal(bytes.NewBuffer(v)); e != nil {
				return nil, e
			}
		case 0x81:
			if len(v) == 1 {
				s := SubscriberState(v[0])
				r.SubscriberInfo.SubscriberState = &s
			}
		case 0xa3:
			r.SubscriberInfo.LocationInformationGPRS = append([]byte(nil), v...)
		case 0x84:
			if len(v) == 1 {
				s := PSSubscriberState(v[0])
				r.SubscriberInfo.PSSubscriberState = &s
			}
		case 0x85:
			r.SubscriberInfo.IMEI = append([]byte(nil), v...)
		case 0x86:
			r.SubscriberInfo.MSClassmark2 = append([]byte(nil), v...)
		case 0x87:
			r.SubscriberInfo.GPRSMSClass = append([]byte(nil), v...)
		case 0xa8:
			r.SubscriberInfo.MNPInfoRes = append([]byte(nil), v...)
		case 0x89:
			r.SubscriberInfo.LastUEActivityTime = append([]byte(nil), v...)
		case 0x8a:
			r.SubscriberInfo.LastRATType = append([]byte(nil), v...)
		case 0x8c:
			if len(v) == 1 {
				s := PSSubscriberState(v[0])
				r.SubscriberInfo.EPSSubscriberState = &s
			}
		case 0xad:
			r.SubscriberInfo.LocationInformationEPS = append([]byte(nil), v...)
		case 0x8e:
			r.SubscriberInfo.TimeZone = append([]byte(nil), v...)
		case 0x8f:
			r.SubscriberInfo.DaylightSavingTime = append([]byte(nil), v...)
		case 0xb0:
			r.SubscriberInfo.LocationInformation5GS = append([]byte(nil), v...)
		}
	}
	return r, nil
}
