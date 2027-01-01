package datalogger

import (
	"maps"
	"testing"

	"github.com/roffe/gocan/v2"
)

func TestRDCMDecode(t *testing.T) {
	for _, c := range []struct {
		frame gocan.Frame
		want  map[string]float64
	}{
		{gocan.NewFrame(rdcmPacketID, []byte{0xFC, 0x03, 0xC2, 0x00, 0x10, 0x01, 0x20, 0x4B}),
			map[string]float64{"RDCM.Supply": 962, "RDCM.ELSDValve": 16, "RDCM.ClutchValve": 288, "RDCM.BoardTemp": 25}},
		{gocan.NewFrame(rdcmPacketID, []byte{0xFD, 0xFF, 0xF6, 10, 11, 12, 13}),
			map[string]float64{"RDCM.CouplingTemp": -10, "RDCM.WheelFL": 10, "RDCM.WheelFR": 11, "RDCM.WheelRL": 12, "RDCM.WheelRR": 13}},
		{gocan.NewFrame(rdcmPacketID, []byte{0xFE, 0x00, 0x32, 0xFF}),
			map[string]float64{"RDCM.ELSDTemp": 50, "RDCM.FaultIndex": 255}},
		{gocan.NewFrame(rdcmStatusID, []byte{0xFD, 0x34, 0x46, 0x50, 0x83, 0x12, 0x9A}),
			map[string]float64{"RDCM.ClutchOut": 0x534, "RDCM.ELSDOut": 0x29A, "RDCM.Temp2": 30, "RDCM.CouplingTempCAN": 40, "RDCM.Fault": 3, "RDCM.Derate": 1}},
	} {
		if got := rdcmDecode(c.frame); !maps.Equal(got, c.want) {
			t.Errorf("%s: %v, want %v", c.frame.String(), got, c.want)
		}
	}
	if got := rdcmDecode(gocan.NewFrame(rdcmPacketID, []byte{0x01})); got != nil {
		t.Errorf("unknown DPID decoded: %v", got)
	}
}
