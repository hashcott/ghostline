package procs

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseLsof(t *testing.T) {
	out := "p312\ncmDNSResponder\nf7\nPUDP\nn*:53\nf8\nPTCP\nn*:53\np900\ncdnsmasq\nf4\nPUDP\nn127.0.0.1:53\n"
	require.Equal(t, []PortOwner{
		{PID: 312, Name: "mDNSResponder", Proto: "udp"},
		{PID: 312, Name: "mDNSResponder", Proto: "tcp"},
		{PID: 900, Name: "dnsmasq", Proto: "udp"},
	}, parseLsof(out))
	require.Empty(t, parseLsof(""))
}

// As on Linux: one entry per process and protocol, and no sockets that
// cannot conflict with Ghostline's 127.0.0.1 / ::1. lsof also lists the
// clients connected to the port, which do not hold it.
func TestParseLsof_OnlyHolders(t *testing.T) {
	out := "p1\nca\nf3\nPUDP\nn*:53\nf4\nPUDP\nn[::1]:53\n" +
		"p2\ncstub\nf3\nPUDP\nn127.0.0.53:53\n" +
		"p3\ncclient\nf3\nPUDP\nn192.168.1.5:50000->192.168.1.1:53\n" +
		"p4\nclan\nf3\nPTCP\nn[fe80:1::1]:53\n"
	require.Equal(t, []PortOwner{
		{PID: 1, Name: "a", Proto: "udp"},
		{PID: 4, Name: "lan", Proto: "tcp"},
	}, parseLsof(out))
}
