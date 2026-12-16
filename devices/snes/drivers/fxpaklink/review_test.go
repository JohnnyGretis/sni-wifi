package fxpaklink

import (
	"context"
	"fmt"
	"github.com/alttpo/snes-devices/protos/sni"
	"github.com/gobwas/ws"
	"github.com/gobwas/ws/wsutil"
	"net"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alttpo/snes-devices/devices"
)

// blocksOf reads the MVN blocks of a generated routine: LDA #n-1, LDX #src, LDY #dest, MVN dest,src.
func blocksOf(code []byte) (blocks []struct {
	bank       byte
	dest, size int
}) {
	for i := 9; i < len(code)-2; i++ {
		if code[i] == 0x54 && code[i-9] == 0xA9 && code[i-6] == 0xA2 && code[i-3] == 0xA0 {
			blocks = append(blocks, struct {
				bank       byte
				dest, size int
			}{
				bank: code[i+1],
				dest: int(code[i-2]) | int(code[i-1])<<8,
				size: (int(code[i-8]) | int(code[i-7])<<8) + 1,
			})
		}
	}
	return
}

// The console copies WRAM with MVN, which stays inside one 64 KiB bank: a write that crosses $F5FFFF/$F60000
// (bank $7E to $7F) must be sent as two.
func TestWRAMWriteDoesNotWrapInsideABank(t *testing.T) {
	for _, c := range []struct {
		addr uint32
		size int
	}{{0xF5FFF0, 0x20}, {0xF5FFFF, 2}, {0xF5F000, 0x2000}, {0xF50000, 0x10000}, {0xF5FF80, 0x300}} {
		t.Run(fmt.Sprintf("%06X+%X", c.addr, c.size), func(t *testing.T) {
			wramWriteStaysInBanks(t, c.addr, c.size)
		})
	}
}

func wramWriteStaysInBanks(t *testing.T, addr uint32, size int) {
	f, _, dev := testDevice(t)
	if _, err := dev.MultiWriteMemory(context.Background(), devices.MemoryWriteRequest{
		RequestAddress: pak(addr), Data: pattern(size),
	}); err != nil {
		t.Fatal(err)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	total := 0
	for _, code := range f.routines {
		for _, b := range blocksOf(code) {
			if b.dest+b.size > 0x10000 {
				t.Errorf("the block wraps inside bank %02X: $%04X + %d runs past $FFFF, so the end lands at the start of the same bank", b.bank, b.dest, b.size)
			}
			total += b.size
		}
	}
	if total != size {
		t.Errorf("blocks carry %d bytes, want %d", total, size)
	}
}

func TestCloseDoesNotWaitForAConnectionBeingMade(t *testing.T) {
	shortTimeouts(t)
	replyTimeout = 4 * time.Second
	var infos atomic.Int32
	text := func(conn net.Conn, s string) { _ = wsutil.WriteServerMessage(conn, ws.OpText, []byte(s)) }
	host := serveHostile(t, func(conn net.Conn, op string) bool {
		switch op {
		case "AppVersion":
			time.Sleep(1500 * time.Millisecond)
			text(conn, `{"Results":["sd2snes-link 1.1.0b21"]}`)
		case "DeviceList":
			text(conn, `{"Results":["SD2SNES sd2snes Mk.III"]}`)
		case "Info":
			infos.Add(1)
			text(conn, `{"Results":["3.0","SD2SNES","/x.sfc"]}`)
		}
		return false
	})
	dev := newDevice(host)
	done := make(chan error, 1)
	go func() {
		_, err := dev.FetchFields(context.Background(), sni.Field_DeviceName)
		done <- err
	}()
	time.Sleep(300 * time.Millisecond)
	start := time.Now()
	_ = dev.Close()
	took := time.Since(start)
	err := <-done
	t.Logf("Close took %v; the request ended with: %v; Info requests sent after Close: %d", took, err, infos.Load())
	if took > 600*time.Millisecond {
		t.Errorf("Close waited %v for a connection that was still being made", took)
	}
	if infos.Load() > 0 {
		t.Errorf("a request ran on a device that had been closed")
	}
}

func TestHugeReadIsRefusedBeforeAnythingIsAllocated(t *testing.T) {
	_, _, dev := testDevice(t)
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("panic: %v", r)
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_, err := dev.MultiReadMemory(ctx, devices.MemoryReadRequest{RequestAddress: pak(0), Size: 1 << 40})
	t.Logf("err = %v", err)
	if err == nil {
		t.Error("a read of a terabyte was accepted")
	}
}
