package types

const (
	Allow = "Allow"
	Deny  = "Deny"
	Log   = "Log"

	ProtocolUDP    = "UDP"
	ProtocolTCP    = "TCP"
	ProtocolICMP   = "ICMP"
	ProtocolICMPv6 = "ICMPv6"
)

type OSType string

var (
	Linux   OSType = "linux"
	Windows OSType = "windows"
)

type OSArch string

var (
	X86 OSType = "x86"
	Arm OSType = "arm"
)

type Brand string

var (
	Nvidia Brand = "nvidia"
	AMD    Brand = "amd"
)
