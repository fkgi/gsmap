package xua

import (
	"bytes"
	"fmt"
	"io"
)

type Cause uint32

const (
	NoTranslationForAnAddressOfSuchNature Cause = 0x0100
	NoTranslationForThisSpecificAddress   Cause = 0x0101
	SubsystemCongestion                   Cause = 0x0102
	SubsystemFailure                      Cause = 0x0103
	UnequippedUser                        Cause = 0x0104
	MtpFailure                            Cause = 0x0105
	NetworkCongestion                     Cause = 0x0106
	Unqualified                           Cause = 0x0107
	ErrorInMessageTransport               Cause = 0x0108
	ErrorInLocalProcessing                Cause = 0x0109
	DestinationCannotPerformReassembly    Cause = 0x010a
	SccpFailure                           Cause = 0x010b
	HopCounterViolation                   Cause = 0x010c
	SegmentationNotSupported              Cause = 0x010d
	SegmentationFailure                   Cause = 0x010e
)

func (c Cause) String() string {
	switch c {
	case NoTranslationForAnAddressOfSuchNature:
		return "no_translation_for_an_address_of_such_nature"
	case NoTranslationForThisSpecificAddress:
		return "no_translation_for_this_specific_address"
	case SubsystemCongestion:
		return "subsystem_congestion"
	case SubsystemFailure:
		return "subsystem_failure"
	case UnequippedUser:
		return "unequipped_user"
	case MtpFailure:
		return "mtp_failure"
	case NetworkCongestion:
		return "network_congestion"
	case Unqualified:
		return "unqualified"
	case ErrorInMessageTransport:
		return "error_in_message_transport"
	case ErrorInLocalProcessing:
		return "error_in_local_processing"
	case DestinationCannotPerformReassembly:
		return "destination_cannot_perform_reassembly"
	case SccpFailure:
		return "sccp_failure"
	case HopCounterViolation:
		return "hop_counter_violation"
	case SegmentationNotSupported:
		return "segmentation_not_supported"
	case SegmentationFailure:
		return "segmentation_failure"
	default:
		return "unknown"
	}
}

/*
UnitData of SCCP

Unitdata (UDT, code=0x09)

	Message type code     F 1 octet
	Protocol class        F 1 octet
	Called party address  V 3- octets
	Calling party address V 3- octets
	Data                  V 2- octets

Unitdata Service (UDTS, code=0x0a)

	Message type code     F 1 octet
	Return cause          F 1 octet
	Called party address  V 3- octets
	Calling party address V 3- octets
	Data                  V 2– octets

Extended Unitdata (XUDT, code=0x11)

	Message type code     F 1 octet
	Protocol class        F 1 octet
	Hop Counter           F 1 octet
	Called party address  V 3- octets
	Calling party address V 3- octets
	Data                  V 2- octets
	Segmentation          O 6 octet
	Importance            O 3 octet
	End of optional param O 1 octet

Extended Unitdata Service (XUDTS, code=0x12)

	Message type code     F 1 octet
	Return cause          F 1 octet
	Hop Counter           F 1 octet
	Called party address  V 3- octets
	Calling party address V 3- octets
	Data                  V 2– octets
	Segmentation          O 6 octet
	Importance            O 3 octet
	End of optional param O 1 octet
*/
type UnitData struct {
	ReturnOnError bool
	ProtocolClass uint8
	HopCounter    uint8
	Cause         Cause
	CgPA          SCCPAddr
	CdPA          SCCPAddr
	Data          []byte
}

func (u *UnitData) marshal() []byte {
	cdpa := u.CdPA.marshalSCCP()
	cgpa := u.CgPA.marshalSCCP()

	ud := new(bytes.Buffer)
	if u.HopCounter == 0 {
		if u.Cause == 0 { // UDT
			ud.WriteByte(0x09)
			if u.ReturnOnError {
				ud.WriteByte((u.ProtocolClass & 0x0f) | 0x80)
			} else {
				ud.WriteByte(u.ProtocolClass & 0x0f)
			}
		} else { // UDTS
			ud.WriteByte(0x0a)
			ud.WriteByte(byte(u.Cause & 0x00ff))
		}
		ud.WriteByte(3)
		ud.WriteByte(3 + byte(len(cdpa)))
		ud.WriteByte(3 + byte(len(cdpa)+len(cgpa)))
	} else {
		if u.Cause == 0 { // XUDT
			ud.WriteByte(0x11)
			if u.ReturnOnError {
				ud.WriteByte((u.ProtocolClass & 0x0f) | 0x80)
			} else {
				ud.WriteByte(u.ProtocolClass & 0x0f)
			}
		} else { // XUDTS
			ud.WriteByte(0x12)
			ud.WriteByte(byte(u.Cause & 0x00ff))
		}
		ud.WriteByte(u.HopCounter)
		ud.WriteByte(4)
		ud.WriteByte(4 + byte(len(cdpa)))
		ud.WriteByte(4 + byte(len(cdpa)+len(cgpa)))
		ud.WriteByte(0x00)
	}

	ud.WriteByte(byte(len(cdpa)))
	ud.Write(cdpa)
	ud.WriteByte(byte(len(cgpa)))
	ud.Write(cgpa)
	ud.WriteByte(byte(len(u.Data)))
	ud.Write(u.Data)

	return ud.Bytes()
}

func (u *UnitData) unmarshal(d []byte) error {
	var pos []byte

	buf := bytes.NewReader(d)
	if t, e := buf.ReadByte(); e != nil {
		return e
	} else {
		switch t {
		case 0x09: // UDT
			if t, e = buf.ReadByte(); e != nil {
				return e
			}
			u.ReturnOnError = t&0x80 == 0x80
			u.ProtocolClass = t & 0x0f
			pos = make([]byte, 3)
		case 0x0a: // UDTS
			if t, e = buf.ReadByte(); e != nil {
				return e
			}
			u.Cause = Cause(t) | 0x0100
			pos = make([]byte, 3)
		case 0x11: // XUDT
			if t, e = buf.ReadByte(); e != nil {
				return e
			}
			u.ReturnOnError = t&0x80 == 0x80
			u.ProtocolClass = t & 0x0f
			if u.HopCounter, e = buf.ReadByte(); e != nil {
				return e
			}
			pos = make([]byte, 4)
		case 0x12: // XUDTS
			if t, e = buf.ReadByte(); e != nil {
				return e
			}
			u.Cause = Cause(t) | 0x0100
			if u.HopCounter, e = buf.ReadByte(); e != nil {
				return e
			}
			pos = make([]byte, 4)
		default:
			return fmt.Errorf("unknown SCCP message type(%x)", t)
		}
	}

	_, e := buf.Read(pos)
	if e != nil {
		return e
	}
	d = make([]byte, buf.Len())
	buf.Read(d)
	buf.Reset(d)

	if _, e := buf.Seek(int64(pos[0])-int64(len(pos)), io.SeekStart); e != nil {
		return e
	}
	if u.CdPA, e = readSCCPAddr(buf); e != nil {
		return e
	}
	if _, e := buf.Seek(int64(pos[1])-int64(len(pos))+1, io.SeekStart); e != nil {
		return e
	}
	if u.CgPA, e = readSCCPAddr(buf); e != nil {
		return e
	}
	if _, e := buf.Seek(int64(pos[2])-int64(len(pos))+2, io.SeekStart); e != nil {
		return e
	}
	if t, e := buf.ReadByte(); e != nil {
		return e
	} else {
		u.Data = make([]byte, t)
		_, e = buf.Read(u.Data)
		return e
	}
}
