package main

import (
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
)

func writeMetrics(w io.Writer, st Status, errCount uint64, version string) {
	writeGauge(w, "pon_access_type", "PON access type (1=EPON, 2=GPON, 0=unknown)", accessTypeValue(st.PON.AccessType))
	if st.PON.AccessType != "" {
		fmt.Fprintln(w, "# HELP pon_access_type_info PON access type information")
		fmt.Fprintln(w, "# TYPE pon_access_type_info gauge")
		fmt.Fprintf(w, "pon_access_type_info{type=%q} 1\n", st.PON.AccessType)
	}
	writeGauge(w, "pon_link_up", "PON link is up (1) or down (0), based on MPCP REGISTERED and authStatus=1", boolFloat(st.PON.LinkUp))
	writeGauge(w, "pon_mpcp_registered", "MPCP registration state (1=REGISTERED)", boolFloat(strings.Contains(st.PON.MPCPState, "REGISTERED")))
	writeGauge(w, "pon_auth_status", "EPON authStatus value (1=authenticated)", intValue(st.PON.AuthStatus))
	writeGauge(w, "pon_los", "PON loss-of-signal status (0=normal)", intValue(st.PON.LOS))

	writeCounter(w, "pon_tx_packets_total", "PON interface transmitted packets", float64(st.PON.TXPackets))
	writeCounter(w, "pon_rx_packets_total", "PON interface received packets", float64(st.PON.RXPackets))

	writeGauge(w, "pon_tx_power_dbm", "PON transmit optical power (max of recent burst samples, dBm)", floatValue(st.PON.TXPowerDBM))
	writeGauge(w, "pon_tx_power_latest_dbm", "PON transmit optical power (latest sample, dBm)", floatValue(st.PON.TXPowerLatestDBM))
	writeGauge(w, "pon_rx_power_dbm", "PON receive optical power (dBm)", floatValue(st.PON.RXPowerDBM))
	writeGauge(w, "pon_voltage_volts", "PON optical module supply voltage (V)", floatValue(st.PON.VoltageV))
	writeGauge(w, "pon_bias_current_milliamps", "PON laser bias current (mA)", floatValue(st.PON.BiasCurrentMA))
	writeGauge(w, "pon_temperature_celsius", "PON optical module temperature (C)", floatValue(st.PON.TemperatureC))

	writeGauge(w, "device_uptime_seconds", "Device uptime in seconds", float64(st.Device.UptimeSeconds))

	fmt.Fprintln(w, "# HELP pon_monitor_up PON monitor process is running")
	fmt.Fprintln(w, "# TYPE pon_monitor_up gauge")
	fmt.Fprintln(w, "pon_monitor_up 1")
	fmt.Fprintln(w, "# HELP pon_monitor_scrape_errors_total Number of collection rounds with at least one error")
	fmt.Fprintln(w, "# TYPE pon_monitor_scrape_errors_total counter")
	fmt.Fprintf(w, "pon_monitor_scrape_errors_total %d\n", errCount)
	fmt.Fprintln(w, "# HELP pon_monitor_info PON monitor build information")
	fmt.Fprintln(w, "# TYPE pon_monitor_info gauge")
	fmt.Fprintf(w, "pon_monitor_info{version=%q,device=%q} 1\n", version, "MSG2200C")
}

func writeGauge(w io.Writer, name, help string, value float64) {
	fmt.Fprintf(w, "# HELP %s %s\n", name, help)
	fmt.Fprintf(w, "# TYPE %s gauge\n", name)
	fmt.Fprintf(w, "%s %s\n", name, formatMetric(value))
}

func writeCounter(w io.Writer, name, help string, value float64) {
	fmt.Fprintf(w, "# HELP %s %s\n", name, help)
	fmt.Fprintf(w, "# TYPE %s counter\n", name)
	fmt.Fprintf(w, "%s %s\n", name, formatMetric(value))
}

func formatMetric(v float64) string {
	if math.IsNaN(v) {
		return "NaN"
	}
	return strconv.FormatFloat(v, 'f', 3, 64)
}

func accessTypeValue(v string) float64 {
	switch strings.ToUpper(v) {
	case "EPON":
		return 1
	case "GPON":
		return 2
	default:
		return 0
	}
}

func boolFloat(v bool) float64 {
	if v {
		return 1
	}
	return 0
}

func floatValue(v *float64) float64 {
	if v == nil {
		return math.NaN()
	}
	return *v
}

func intValue(v *int) float64 {
	if v == nil {
		return math.NaN()
	}
	return float64(*v)
}
