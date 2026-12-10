package ecu

import symbol "github.com/roffe/ecusymbol"

// rdcmProfile is the XWD rear drive control module (Haldex gen 4 with eLSD):
// binary editing only.
var rdcmProfile = Profile{
	Name: "RDCM",
	Type: symbol.ECU_RDCM,
}
