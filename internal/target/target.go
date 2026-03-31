package target

import (
	"encoding/binary"
	"fmt"
	"net"
	"sort"
	"strconv"
	"strings"
)

type Endpoint struct {
	IP   string
	Port int
}

func ExpandCIDR(cidr string) ([]string, error) {
	ip, ipNet, err := net.ParseCIDR(strings.TrimSpace(cidr))
	if err != nil {
		return nil, err
	}

	ipv4 := ip.To4()
	if ipv4 == nil {
		return nil, fmt.Errorf("only IPv4 CIDR is supported")
	}

	mask := binary.BigEndian.Uint32(ipNet.Mask)
	network := binary.BigEndian.Uint32(ipv4) & mask
	broadcast := network | ^mask

	total := int64(broadcast-network) + 1
	results := make([]string, 0, total)

	for n := network; n <= broadcast; n++ {
		// For subnets larger than 2 hosts, skip network and broadcast address.
		if total > 2 && (n == network || n == broadcast) {
			continue
		}
		var b [4]byte
		binary.BigEndian.PutUint32(b[:], n)
		results = append(results, net.IP(b[:]).String())
		if n == ^uint32(0) {
			break
		}
	}

	return results, nil
}

func ParsePorts(raw string) ([]int, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, fmt.Errorf("ports cannot be empty")
	}

	seen := map[int]struct{}{}
	tokens := strings.Split(raw, ",")
	for _, token := range tokens {
		part := strings.TrimSpace(token)
		if part == "" {
			continue
		}

		if strings.Contains(part, "-") {
			rangeParts := strings.Split(part, "-")
			if len(rangeParts) != 2 {
				return nil, fmt.Errorf("invalid port range: %s", part)
			}
			start, err := parsePort(rangeParts[0])
			if err != nil {
				return nil, fmt.Errorf("invalid range start %q: %w", rangeParts[0], err)
			}
			end, err := parsePort(rangeParts[1])
			if err != nil {
				return nil, fmt.Errorf("invalid range end %q: %w", rangeParts[1], err)
			}
			if start > end {
				return nil, fmt.Errorf("invalid range %s: start is greater than end", part)
			}
			for p := start; p <= end; p++ {
				seen[p] = struct{}{}
			}
			continue
		}

		p, err := parsePort(part)
		if err != nil {
			return nil, fmt.Errorf("invalid port %q: %w", part, err)
		}
		seen[p] = struct{}{}
	}

	if len(seen) == 0 {
		return nil, fmt.Errorf("no valid ports found")
	}

	ports := make([]int, 0, len(seen))
	for p := range seen {
		ports = append(ports, p)
	}
	sort.Ints(ports)
	return ports, nil
}

func parsePort(s string) (int, error) {
	port, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return 0, err
	}
	if port < 1 || port > 65535 {
		return 0, fmt.Errorf("port out of range")
	}
	return port, nil
}
