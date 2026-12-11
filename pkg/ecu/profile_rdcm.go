package ecu

import symbol "github.com/roffe/ecusymbol"

// rdcmProfile is the XWD rear drive control module (Haldex gen 4 with eLSD) on
// the P-bus: binary editing, and logging of the PIDs it offers plus its 0x210
// status frame.
var rdcmProfile = Profile{
	Name:      "RDCM",
	Type:      symbol.ECU_RDCM,
	CANRate:   500,
	CANFilter: func(string) []uint32 { return []uint32{0x64F, 0x54F, 0x210} },
}
