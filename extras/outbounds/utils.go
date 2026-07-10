package outbounds

import "net"

// splitIPv4IPv6 gets the first IPv4 and IPv6 address from a list of IP addresses.
// Both of the return values can be nil when no IPv4 or IPv6 address is found.
func splitIPv4IPv6(ips []net.IP) (ipv4, ipv6 net.IP) {
	ipv4s, ipv6s := splitIPv4IPv6All(ips)
	if len(ipv4s) > 0 {
		ipv4 = ipv4s[0]
	}
	if len(ipv6s) > 0 {
		ipv6 = ipv6s[0]
	}
	return ipv4, ipv6
}

func splitIPv4IPv6All(ips []net.IP) (ipv4s, ipv6s []net.IP) {
	for _, ip := range ips {
		if ip.To4() != nil {
			ipv4s = append(ipv4s, ip)
		} else {
			ipv6s = append(ipv6s, ip)
		}
	}
	return ipv4s, ipv6s
}

// tryParseIP tries to parse the host string in the AddrEx as an IP address.
// If the host is indeed an IP address, it will fill the ResolveInfo with the
// parsed IP address and return true. Otherwise, it will return false.
func tryParseIP(addr *AddrEx) bool {
	if ip := net.ParseIP(addr.Host); ip != nil {
		addr.ResolveInfo = &ResolveInfo{}
		if ip.To4() != nil {
			addr.ResolveInfo.IPv4 = ip
			addr.ResolveInfo.IPv4s = []net.IP{ip}
		} else {
			addr.ResolveInfo.IPv6 = ip
			addr.ResolveInfo.IPv6s = []net.IP{ip}
		}
		return true
	}
	return false
}
