package datalogger

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/roffe/gocan/v2"
	"github.com/roffe/gocan/v2/gmlan"
)

// The RDCM has no memory read, only a dozen PIDs. Six of them go into the
// three dynamic DPIDs, streamed on 0x54F, next to the module's own 0x210
// frame. Values are raw where the unit is not known yet.

const (
	rdcmRequestID  = 0x24F
	rdcmResponseID = 0x64F
	rdcmPacketID   = 0x54F
	rdcmStatusID   = 0x210
)

// rdcmDPIDs: two PIDs each keeps every $2C request in a single frame.
var rdcmDPIDs = []struct {
	dpid byte
	pids [2]uint16
}{
	{0xFC, [2]uint16{0x0001, 0x0002}},
	{0xFD, [2]uint16{0x0003, 0x0005}},
	{0xFE, [2]uint16{0x0004, 0x0006}},
}

var rdcmChannels = []string{
	"RDCM.Supply", "RDCM.ELSDValve", "RDCM.ClutchValve", "RDCM.BoardTemp",
	"RDCM.CouplingTemp", "RDCM.WheelFL", "RDCM.WheelFR", "RDCM.WheelRL", "RDCM.WheelRR",
	"RDCM.ELSDTemp", "RDCM.FaultIndex",
	"RDCM.ClutchOut", "RDCM.ELSDOut", "RDCM.Temp2", "RDCM.CouplingTempCAN", "RDCM.Fault", "RDCM.Derate",
}

type RDCMClient struct {
	*BaseLogger
}

// NewRDCM logs a fixed channel set: map symbols are calibration, not live data.
func NewRDCM(cfg Config, lw LogWriter) (IClient, error) {
	cfg.Symbols = nil
	return &RDCMClient{BaseLogger: NewBaseLogger(cfg, lw)}, nil
}

func (c *RDCMClient) GetRAM(uint32, uint32) ([]byte, error) {
	return nil, fmt.Errorf("the RDCM has no memory read")
}

func (c *RDCMClient) SetRAM(uint32, []byte) error {
	return fmt.Errorf("the RDCM has no memory write")
}

func (c *RDCMClient) Start(pctx context.Context) error {
	defer c.secondTicker.Stop()
	defer c.lw.Close()

	ctx, cancel := context.WithCancel(pctx)
	defer cancel()

	cl, err := gocan.OpenAdapter(ctx, c.Device, gocan.WithEventFunc(func(e gocan.Event) {
		c.OnMessage(e.String())
		if e.Type == gocan.EventTypeError {
			c.onError()
		}
	}))
	if err != nil {
		return err
	}
	defer cl.Close()
	ctx = cl.Context()

	for _, n := range rdcmChannels {
		c.sysvars.Set(n, 0)
	}
	channels := c.buildChannels()
	frames := cl.Subscribe(ctx, rdcmPacketID, rdcmStatusID)

	for _, d := range rdcmDPIDs {
		req := []byte{6, 0x2C, d.dpid, byte(d.pids[0] >> 8), byte(d.pids[0]), byte(d.pids[1] >> 8), byte(d.pids[1])}
		rctx, rcancel := context.WithTimeout(ctx, 300*time.Millisecond)
		resp, err := cl.Request(rctx, gocan.NewFrame(rdcmRequestID, req), rdcmResponseID)
		rcancel()
		if err != nil {
			return fmt.Errorf("define DPID %02X: %w", d.dpid, err)
		}
		if resp.Data[1] != 0x6C {
			return fmt.Errorf("define DPID %02X: % X", d.dpid, resp.Bytes())
		}
	}
	if err := cl.Send(ctx, gocan.NewFrame(rdcmRequestID, []byte{5, 0xAA, 0x04, 0xFC, 0xFD, 0xFE})); err != nil {
		return err
	}
	defer func() {
		_ = cl.Send(context.Background(), gocan.NewFrame(rdcmRequestID, []byte{2, 0xAA, 0x00}))
		_ = gmlan.New(cl, rdcmRequestID, rdcmResponseID).ReturnToNormalMode(context.Background())
	}()
	c.OnMessage("RDCM streaming DPIDs FC FD FE")

	write := time.NewTicker(time.Second / time.Duration(max(c.Rate, 1)))
	defer write.Stop()
	present := time.NewTicker(2 * time.Second)
	defer present.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-c.quitChan:
			c.OnMessage("Stopped logging..")
			return nil
		case <-c.secondTicker.C:
			c.FpsCounter(c.capturePerSecond)
			c.resetPerSecond()
		case <-present.C:
			if err := cl.Send(ctx, gocan.NewFrame(0x101, []byte{0xFE, 0x01, 0x3E})); err != nil {
				c.onError()
			}
		case f := <-frames:
			for name, v := range rdcmDecode(f) {
				c.publishSysvar(name, v)
			}
		case t := <-write.C:
			if err := c.lw.Write(t, channels); err != nil {
				log.Println(err)
				c.onError()
			}
			c.onCapture(t)
		}
	}
}

func rdcmDecode(f gocan.Frame) map[string]float64 {
	d := f.Data
	be := func(i int) float64 { return float64(uint16(d[i])<<8 | uint16(d[i+1])) }
	sbe := func(i int) float64 { return float64(int16(uint16(d[i])<<8 | uint16(d[i+1]))) }
	switch {
	case f.ID == rdcmPacketID && d[0] == 0xFC:
		return map[string]float64{"RDCM.Supply": be(1), "RDCM.ELSDValve": be(3), "RDCM.ClutchValve": be(5), "RDCM.BoardTemp": float64(d[7]) - 50}
	case f.ID == rdcmPacketID && d[0] == 0xFD:
		return map[string]float64{"RDCM.CouplingTemp": sbe(1), "RDCM.WheelFL": float64(d[3]), "RDCM.WheelFR": float64(d[4]), "RDCM.WheelRL": float64(d[5]), "RDCM.WheelRR": float64(d[6])}
	case f.ID == rdcmPacketID && d[0] == 0xFE:
		return map[string]float64{"RDCM.ELSDTemp": sbe(1), "RDCM.FaultIndex": float64(d[3])}
	case f.ID == rdcmStatusID:
		return map[string]float64{
			"RDCM.ClutchOut":       float64(uint16(d[0]&7)<<8 | uint16(d[1])),
			"RDCM.ELSDOut":         float64(uint16(d[5]&3)<<8 | uint16(d[6])),
			"RDCM.Temp2":           float64(d[2]) - 40,
			"RDCM.CouplingTempCAN": float64(d[3]) - 40,
			"RDCM.Fault":           float64(d[4] & 3),
			"RDCM.Derate":          float64(d[4] >> 7),
		}
	}
	return nil
}
