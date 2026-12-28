package ecu

import symbol "github.com/roffe/ecusymbol"

// t8mcpProfile is the Trionic 8 throttle supervisor: binary editing only.
var t8mcpProfile = Profile{
	Name: "T8 MCP",
	Type: symbol.ECU_T8MCP,
}
