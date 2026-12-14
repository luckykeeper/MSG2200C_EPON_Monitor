package main

import (
	"math"
	"testing"
)

func almostEqual(a, b, tolerance float64) bool {
	return math.Abs(a-b) <= tolerance
}

func TestParseDDMI(t *testing.T) {
	text := `Supply Voltage = 32872
Tx Bias Current = 08510
Temperature = 07082
Tx power = 16860
Rx Power = 00089
`
	v, err := parseDDMI(text)
	if err != nil {
		t.Fatal(err)
	}
	if v.VoltageRaw != 32872 || v.BiasRaw != 8510 || v.TemperatureRaw != 7082 || v.TXPowerRaw != 16860 || v.RXPowerRaw != 89 {
		t.Fatalf("unexpected raw values: %+v", v)
	}
	if got := float64(v.VoltageRaw) * 0.1 / 1000.0; !almostEqual(got, 3.2872, 0.0001) {
		t.Fatalf("voltage = %v", got)
	}
	if got := float64(v.BiasRaw) * 2.0 / 1000.0; !almostEqual(got, 17.02, 0.001) {
		t.Fatalf("bias = %v", got)
	}
	if got := float64(v.TemperatureRaw) / 256.0; !almostEqual(got, 27.664, 0.001) {
		t.Fatalf("temperature = %v", got)
	}
	if got := dbmFromRaw(v.TXPowerRaw); !almostEqual(got, 2.268, 0.01) {
		t.Fatalf("tx dbm = %v", got)
	}
	if got := dbmFromRaw(v.RXPowerRaw); !almostEqual(got, -20.506, 0.01) {
		t.Fatalf("rx dbm = %v", got)
	}
}

func TestParseDDMIHexFallback(t *testing.T) {
	v, err := parseDDMI("Tx power = 1b4\nRx Power = 5a\n")
	if err != nil {
		t.Fatal(err)
	}
	if v.TXPowerRaw != 0x1b4 {
		t.Fatalf("tx raw = %d", v.TXPowerRaw)
	}
	if v.RXPowerRaw != 0x5a {
		t.Fatalf("rx raw = %d", v.RXPowerRaw)
	}
}

func TestParseNetDev(t *testing.T) {
	text := `Inter-|   Receive                                                |  Transmit
 face |bytes    packets errs drop fifo frame compressed multicast|bytes    packets errs drop fifo colls carrier compressed
    lo:       0       0    0    0    0     0          0         0        0       0    0    0    0     0       0          0
   pon: 815456386  611618    0    0    0     0          0         0 20924434   44817    0    0    0     0       0          0
`
	rx, tx, err := parseNetDev(text, "pon")
	if err != nil {
		t.Fatal(err)
	}
	if rx != 611618 || tx != 44817 {
		t.Fatalf("rx=%d tx=%d", rx, tx)
	}
}

func TestParseNetDevMissing(t *testing.T) {
	if _, _, err := parseNetDev("   eth0: 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16\n", "pon"); err == nil {
		t.Fatal("expected error for missing interface")
	}
}

func TestParseAuthStatus(t *testing.T) {
	got, err := parseAuthStatus("authStatus = 1\n")
	if err != nil {
		t.Fatal(err)
	}
	if got != 1 {
		t.Fatalf("auth = %d", got)
	}
	if _, err := parseAuthStatus("no status"); err == nil {
		t.Fatal("expected error")
	}
}

func TestParseLOS(t *testing.T) {
	got, err := parseLOS("LOS status = 0\n")
	if err != nil {
		t.Fatal(err)
	}
	if got != 0 {
		t.Fatalf("los = %d", got)
	}
}

func TestParseAccessType(t *testing.T) {
	text := "\n Mode: EPON\n EPON LLID 0 MPCP Disc State: REGISTERED \n"
	if got := parseAccessType(text); got != "EPON" {
		t.Fatalf("access type = %q", got)
	}
	if got := parseAccessType("Mode: gpon\n"); got != "GPON" {
		t.Fatalf("access type = %q", got)
	}
}

func TestParseMPCPState(t *testing.T) {
	text := " EPON LLID 0 MPCP Disc State: REGISTERED \n"
	if got := parseMPCPState(text); got != "REGISTERED" {
		t.Fatalf("state = %q", got)
	}
}

func TestHumanUptime(t *testing.T) {
	cases := map[uint64]string{
		45:    "45秒",
		125:   "2分 5秒",
		3661:  "1小时 1分 1秒",
		90061: "1天 1小时 1分",
	}
	for seconds, want := range cases {
		if got := humanUptime(seconds); got != want {
			t.Fatalf("humanUptime(%d) = %q, want %q", seconds, got, want)
		}
	}
}
