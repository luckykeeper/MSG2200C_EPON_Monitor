package main

import (
	"context"
	"fmt"
	"math"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	ponInfoPath = "/proc/xpon/ponInfo"
	ddmiPath    = "/proc/pon_phy/DDMI_check_8472"
	losPath     = "/proc/pon_phy/LOS"
	netDevPath  = "/proc/net/dev"
	uptimePath  = "/proc/uptime"
	authCmdPath = "/userfs/bin/oamcfgCmd"
)

type DeviceStatus struct {
	Hostname      string `json:"hostname"`
	UptimeSeconds uint64 `json:"uptime_seconds"`
	UptimeHuman   string `json:"uptime_human"`
}

type PONStatus struct {
	AccessType       string   `json:"access_type"`
	LinkUp           bool     `json:"link_up"`
	MPCPState        string   `json:"mpcp_state"`
	AuthStatus       *int     `json:"auth_status"`
	LOS              *int     `json:"los"`
	TXPackets        uint64   `json:"tx_packets"`
	RXPackets        uint64   `json:"rx_packets"`
	TXPowerDBM       *float64 `json:"tx_power_dbm"`
	TXPowerLatestDBM *float64 `json:"tx_power_latest_dbm"`
	RXPowerDBM       *float64 `json:"rx_power_dbm"`
	VoltageV         *float64 `json:"voltage_v"`
	BiasCurrentMA    *float64 `json:"bias_current_ma"`
	TemperatureC     *float64 `json:"temperature_c"`
}

type Status struct {
	Timestamp string       `json:"timestamp"`
	Device    DeviceStatus `json:"device"`
	PON       PONStatus    `json:"pon"`
	Errors    []string     `json:"errors,omitempty"`
}

type Collector struct {
	mu        sync.Mutex
	last      Status
	lastAt    time.Time
	txSamples []float64
	errCount  uint64
	version   string
}

func NewCollector(version string) *Collector {
	return &Collector{version: version}
}

func (c *Collector) Get(ctx context.Context) Status {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Cache for 2s: the UI polls every 5s and Prometheus may scrape
	// independently; avoid exec'ing oamcfgCmd and reading procfs repeatedly.
	if !c.lastAt.IsZero() && time.Since(c.lastAt) < 2*time.Second {
		return c.last
	}

	st := c.collect(ctx)
	if len(st.Errors) > 0 {
		c.errCount++
	}
	c.last = st
	c.lastAt = time.Now()
	return st
}

func (c *Collector) ErrorCount() uint64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.errCount
}

func (c *Collector) collect(ctx context.Context) Status {
	st := Status{
		Timestamp: time.Now().Format(time.RFC3339),
		Errors:    []string{},
	}

	if hostname, err := os.Hostname(); err == nil {
		st.Device.Hostname = hostname
	} else {
		st.Errors = append(st.Errors, "hostname: "+err.Error())
	}

	if uptime, err := readUptime(); err == nil {
		st.Device.UptimeSeconds = uptime
		st.Device.UptimeHuman = humanUptime(uptime)
	} else {
		st.Errors = append(st.Errors, "uptime: "+err.Error())
	}

	ponInfo, err := os.ReadFile(ponInfoPath)
	if err != nil {
		st.Errors = append(st.Errors, "ponInfo: "+err.Error())
	} else {
		st.PON.AccessType = parseAccessType(string(ponInfo))
		st.PON.MPCPState = parseMPCPState(string(ponInfo))
	}

	auth, err := readAuthStatus(ctx)
	if err != nil {
		st.Errors = append(st.Errors, "authStatus: "+err.Error())
	} else {
		st.PON.AuthStatus = intPtr(auth)
	}

	if los, err := readLOS(); err == nil {
		st.PON.LOS = intPtr(los)
	} else {
		st.Errors = append(st.Errors, "los: "+err.Error())
	}

	if rx, tx, err := readNetDev("pon"); err == nil {
		st.PON.RXPackets = rx
		st.PON.TXPackets = tx
	} else {
		st.Errors = append(st.Errors, "netdev: "+err.Error())
	}

	if ddmi, err := readDDMI(); err == nil {
		if ddmi.TXPowerRaw > 0 {
			latest := dbmFromRaw(ddmi.TXPowerRaw)
			st.PON.TXPowerLatestDBM = floatPtr(latest)
			c.txSamples = append(c.txSamples, latest)
			if len(c.txSamples) > 30 {
				c.txSamples = c.txSamples[len(c.txSamples)-30:]
			}
			max := c.txSamples[0]
			for _, v := range c.txSamples[1:] {
				if v > max {
					max = v
				}
			}
			st.PON.TXPowerDBM = floatPtr(max)
		}
		if ddmi.RXPowerRaw > 0 {
			st.PON.RXPowerDBM = floatPtr(dbmFromRaw(ddmi.RXPowerRaw))
		}
		if ddmi.VoltageRaw > 0 {
			st.PON.VoltageV = floatPtr(float64(ddmi.VoltageRaw) * 0.1 / 1000.0)
		}
		if ddmi.BiasRaw > 0 {
			st.PON.BiasCurrentMA = floatPtr(float64(ddmi.BiasRaw) * 2.0 / 1000.0)
		}
		if ddmi.TemperatureRaw > 0 {
			st.PON.TemperatureC = floatPtr(float64(ddmi.TemperatureRaw) / 256.0)
		}
	} else {
		st.Errors = append(st.Errors, "ddmi: "+err.Error())
	}

	st.PON.LinkUp = st.PON.AuthStatus != nil && *st.PON.AuthStatus == 1 &&
		strings.Contains(st.PON.MPCPState, "REGISTERED")

	if len(st.Errors) == 0 {
		st.Errors = nil
	}
	return st
}

type ddmiValues struct {
	VoltageRaw     uint64
	BiasRaw        uint64
	TemperatureRaw uint64
	TXPowerRaw     uint64
	RXPowerRaw     uint64
}

var ddmiLineRe = regexp.MustCompile(`(?m)^\s*(Supply Voltage|Tx Bias Current|Temperature|Tx power|Rx Power)\s*=\s*([0-9A-Fa-f]+)\s*$`)

func readDDMI() (ddmiValues, error) {
	data, err := os.ReadFile(ddmiPath)
	if err != nil {
		return ddmiValues{}, err
	}
	return parseDDMI(string(data))
}

func parseDDMI(text string) (ddmiValues, error) {
	var v ddmiValues
	found := 0
	for _, m := range ddmiLineRe.FindAllStringSubmatch(text, -1) {
		raw, err := parseUintFlexible(m[2])
		if err != nil {
			continue
		}
		switch m[1] {
		case "Supply Voltage":
			v.VoltageRaw = raw
		case "Tx Bias Current":
			v.BiasRaw = raw
		case "Temperature":
			v.TemperatureRaw = raw
		case "Tx power":
			v.TXPowerRaw = raw
		case "Rx Power":
			v.RXPowerRaw = raw
		}
		found++
	}
	if found == 0 {
		return v, fmt.Errorf("no DDMI values")
	}
	return v, nil
}

func parseUintFlexible(s string) (uint64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, fmt.Errorf("empty")
	}
	if v, err := strconv.ParseUint(s, 10, 64); err == nil {
		return v, nil
	}
	return strconv.ParseUint(s, 16, 64)
}

func dbmFromRaw(raw uint64) float64 {
	return 10.0 * math.Log10(float64(raw)*0.1/1000.0)
}

func readNetDev(ifname string) (rxPackets, txPackets uint64, err error) {
	data, err := os.ReadFile(netDevPath)
	if err != nil {
		return 0, 0, err
	}
	return parseNetDev(string(data), ifname)
}

func parseNetDev(text, ifname string) (rxPackets, txPackets uint64, err error) {
	prefix := ifname + ":"
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, prefix) {
			continue
		}
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}
		fields := strings.Fields(parts[1])
		if len(fields) < 16 {
			return 0, 0, fmt.Errorf("short netdev line for %s", ifname)
		}
		rx, err := strconv.ParseUint(fields[1], 10, 64)
		if err != nil {
			return 0, 0, fmt.Errorf("rx packets: %w", err)
		}
		tx, err := strconv.ParseUint(fields[9], 10, 64)
		if err != nil {
			return 0, 0, fmt.Errorf("tx packets: %w", err)
		}
		return rx, tx, nil
	}
	return 0, 0, fmt.Errorf("interface %s not found", ifname)
}

func readUptime() (uint64, error) {
	data, err := os.ReadFile(uptimePath)
	if err != nil {
		return 0, err
	}
	fields := strings.Fields(string(data))
	if len(fields) == 0 {
		return 0, fmt.Errorf("empty uptime")
	}
	seconds, err := strconv.ParseFloat(fields[0], 64)
	if err != nil {
		return 0, err
	}
	return uint64(seconds), nil
}

func readLOS() (int, error) {
	data, err := os.ReadFile(losPath)
	if err != nil {
		return 0, err
	}
	return parseLOS(string(data))
}

func parseLOS(text string) (int, error) {
	m := regexp.MustCompile(`LOS status\s*=\s*(\d+)`).FindStringSubmatch(text)
	if len(m) != 2 {
		return 0, fmt.Errorf("LOS status not found")
	}
	v, err := strconv.Atoi(m[1])
	if err != nil {
		return 0, err
	}
	return v, nil
}

func readAuthStatus(ctx context.Context) (int, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	out, err := exec.CommandContext(ctx, authCmdPath, "get", "authStatus").CombinedOutput()
	if err != nil {
		return 0, fmt.Errorf("%v: %s", err, strings.TrimSpace(string(out)))
	}
	return parseAuthStatus(string(out))
}

func parseAuthStatus(text string) (int, error) {
	m := regexp.MustCompile(`authStatus\s*=\s*(\d+)`).FindStringSubmatch(text)
	if len(m) != 2 {
		return 0, fmt.Errorf("authStatus not found")
	}
	v, err := strconv.Atoi(m[1])
	if err != nil {
		return 0, err
	}
	return v, nil
}

func parseAccessType(text string) string {
	for _, line := range strings.Split(text, "\n") {
		if strings.Contains(line, "Mode:") {
			parts := strings.SplitN(line, "Mode:", 2)
			return strings.ToUpper(strings.TrimSpace(parts[1]))
		}
	}
	return ""
}

func parseMPCPState(text string) string {
	for _, line := range strings.Split(text, "\n") {
		if strings.Contains(line, "MPCP Disc State:") {
			parts := strings.SplitN(line, "MPCP Disc State:", 2)
			return strings.TrimSpace(parts[1])
		}
	}
	return ""
}

func humanUptime(seconds uint64) string {
	days := seconds / 86400
	hours := (seconds % 86400) / 3600
	minutes := (seconds % 3600) / 60
	secs := seconds % 60
	if days > 0 {
		return fmt.Sprintf("%d天 %d小时 %d分", days, hours, minutes)
	}
	if hours > 0 {
		return fmt.Sprintf("%d小时 %d分 %d秒", hours, minutes, secs)
	}
	if minutes > 0 {
		return fmt.Sprintf("%d分 %d秒", minutes, secs)
	}
	return fmt.Sprintf("%d秒", secs)
}

func intPtr(v int) *int           { return &v }
func floatPtr(v float64) *float64 { return &v }
