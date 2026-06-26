package calculator

import (
	"fmt"
	"math"
	"math/big"
	"net"
	"sort"
	"strconv"
	"strings"
)

// CalculateSubnetInfo calculates basic subnet information for IPv4 or IPv6 networks
func (c *Calculator) CalculateSubnetInfo(cidr string, forceIPv6 bool) (*SubnetInfo, error) {
	_, network, err := net.ParseCIDR(cidr)
	if err != nil {
		return nil, fmt.Errorf("invalid CIDR notation '%s': %v", cidr, err)
	}

	isIPv6 := network.IP.To4() == nil || forceIPv6

	info := &SubnetInfo{
		Network:      network.IP.String(),
		PrefixLength: getPrefixLength(network),
		IsIPv6:       isIPv6,
	}

	if isIPv6 {
		c.calculateIPv6Info(network, info)
	} else {
		c.calculateIPv4Info(network, info)
	}

	return info, nil
}

func (c *Calculator) calculateIPv4Info(network *net.IPNet, info *SubnetInfo) {
	prefixLen, _ := network.Mask.Size()

	// Calculate broadcast address
	broadcast := make(net.IP, len(network.IP))
	copy(broadcast, network.IP)
	for i := range broadcast {
		broadcast[i] |= ^network.Mask[i]
	}
	info.Broadcast = broadcast.String()
	info.SubnetMask = net.IP(network.Mask).String()

	// Calculate hosts
	if prefixLen >= 31 {
		// /31 or /32 networks - no usable hosts
		info.FirstHost = network.IP.String()
		info.LastHost = broadcast.String()
		info.UsableHosts = 0
	} else {
		// First usable host
		firstHost := make(net.IP, len(network.IP))
		copy(firstHost, network.IP)
		firstHost[len(firstHost)-1]++
		info.FirstHost = firstHost.String()

		// Last usable host
		lastHost := make(net.IP, len(broadcast))
		copy(lastHost, broadcast)
		lastHost[len(lastHost)-1]--
		info.LastHost = lastHost.String()

		// Calculate number of usable hosts
		hostBits := 32 - prefixLen
		totalAddresses := uint64(1) << hostBits
		info.UsableHosts = totalAddresses - 2 // Subtract network and broadcast
	}
}

func (c *Calculator) calculateIPv6Info(network *net.IPNet, info *SubnetInfo) {
	prefixLen, _ := network.Mask.Size()

	// For IPv6, broadcast is the last address in the network
	broadcast := make(net.IP, len(network.IP))
	copy(broadcast, network.IP)
	for i := range broadcast {
		broadcast[i] |= ^network.Mask[i]
	}
	info.Broadcast = broadcast.String()
	info.SubnetMask = net.IP(network.Mask).String()

	if prefixLen == 128 {
		// /128 network - single host
		info.FirstHost = network.IP.String()
		info.LastHost = broadcast.String()
		info.UsableHosts = 0
	} else {
		// First usable host (network + 1)
		firstHost := make(net.IP, len(network.IP))
		copy(firstHost, network.IP)
		incrementIP(firstHost)
		info.FirstHost = firstHost.String()

		info.LastHost = broadcast.String()

		// Calculate number of usable hosts (avoiding overflow for large networks)
		hostBits := 128 - prefixLen
		if hostBits > 63 {
			// Very large network, use max uint64
			info.UsableHosts = ^uint64(0)
		} else {
			totalAddresses := uint64(1) << hostBits
			info.UsableHosts = totalAddresses - 1 // Subtract network address
		}
	}
}

// SplitSubnet splits a subnet into smaller subnets
func (c *Calculator) SplitSubnet(cidr, newPrefixStr string, forceIPv6 bool) ([]string, error) {
	_, network, err := net.ParseCIDR(cidr)
	if err != nil {
		return nil, fmt.Errorf("invalid CIDR notation '%s': %v", cidr, err)
	}

	// Remove '/' if present
	newPrefixStr = strings.TrimPrefix(newPrefixStr, "/")
	newPrefix, err := strconv.Atoi(newPrefixStr)
	if err != nil {
		return nil, fmt.Errorf("invalid prefix length: %s", newPrefixStr)
	}

	currentPrefix := getPrefixLength(network)
	if newPrefix <= currentPrefix {
		return nil, fmt.Errorf("new prefix /%d must be larger than current /%d", newPrefix, currentPrefix)
	}

	isIPv6 := network.IP.To4() == nil || forceIPv6
	maxPrefix := 32
	if isIPv6 {
		maxPrefix = 128
	}

	if newPrefix > maxPrefix {
		return nil, fmt.Errorf("prefix length /%d is too large for %s", newPrefix, networkType(isIPv6))
	}

	subnets := c.generateSubnets(network, newPrefix)
	return subnets, nil
}

// CheckOverlap checks if two networks overlap
func (c *Calculator) CheckOverlap(cidr1, cidr2 string) (bool, error) {
	_, net1, err := net.ParseCIDR(cidr1)
	if err != nil {
		return false, fmt.Errorf("invalid first network '%s': %v", cidr1, err)
	}

	_, net2, err := net.ParseCIDR(cidr2)
	if err != nil {
		return false, fmt.Errorf("invalid second network '%s': %v", cidr2, err)
	}

	return net1.Contains(net2.IP) || net2.Contains(net1.IP), nil
}

// CalculateSubnetForHosts calculates required subnet size for given host count
func (c *Calculator) CalculateSubnetForHosts(hostCount int, ipv6 bool) (int, uint64, error) {
	if hostCount < 1 {
		return 0, 0, fmt.Errorf("host count must be at least 1")
	}

	maxPrefix := 32
	maxHosts := uint64(1) << 30 // 2^30 for IPv4
	if ipv6 {
		maxPrefix = 128
		maxHosts = uint64(1) << 63 // Large but not overflow
	}

	if uint64(hostCount) > maxHosts {
		return 0, 0, fmt.Errorf("host count too large for %s", networkType(ipv6))
	}

	// For IPv4, need 2 extra addresses (network + broadcast)
	// For IPv6, only network address is reserved
	requiredAddresses := uint64(hostCount)
	if !ipv6 {
		requiredAddresses += 2
	} else {
		requiredAddresses += 1
	}

	// Find minimum prefix length
	hostBits := int(math.Ceil(math.Log2(float64(requiredAddresses))))
	prefixLength := maxPrefix - hostBits

	totalAddresses := uint64(1) << hostBits
	return prefixLength, totalAddresses, nil
}

// VLSMCalculate performs Variable Length Subnet Masking calculation
func (c *Calculator) VLSMCalculate(baseNetwork string, hostRequirements []int) ([]VLSMAllocation, error) {
	_, network, err := net.ParseCIDR(baseNetwork)
	if err != nil {
		return nil, fmt.Errorf("invalid base network '%s': %v", baseNetwork, err)
	}

	isIPv6 := network.IP.To4() == nil

	// Create indexed requirements and sort by size (descending)
	type indexedReq struct {
		index int
		hosts int
	}

	reqs := make([]indexedReq, len(hostRequirements))
	for i, hosts := range hostRequirements {
		reqs[i] = indexedReq{index: i, hosts: hosts}
	}

	sort.Slice(reqs, func(i, j int) bool {
		return reqs[i].hosts > reqs[j].hosts
	})

	allocations := make([]VLSMAllocation, 0, len(hostRequirements))
	currentNetwork := network

	for _, req := range reqs {
		prefixLen, _, err := c.CalculateSubnetForHosts(req.hosts, isIPv6)
		if err != nil {
			return nil, err
		}

		subnet, remaining, err := c.allocateSubnet(currentNetwork, prefixLen, isIPv6)
		if err != nil {
			return nil, fmt.Errorf("cannot allocate subnet for %d hosts: %v", req.hosts, err)
		}

		hostsAvailable := c.calculateHostsInSubnet(subnet, isIPv6)
		allocations = append(allocations, VLSMAllocation{
			Index:          req.index,
			HostsRequired:  req.hosts,
			Subnet:         subnet.String(),
			HostsAvailable: hostsAvailable,
		})

		currentNetwork = remaining
		if currentNetwork == nil {
			break
		}
	}

	// Sort back to original order
	sort.Slice(allocations, func(i, j int) bool {
		return allocations[i].Index < allocations[j].Index
	})

	return allocations, nil
}

// Helper functions

func getPrefixLength(network *net.IPNet) int {
	prefixLen, _ := network.Mask.Size()
	return prefixLen
}

func networkType(isIPv6 bool) string {
	if isIPv6 {
		return "IPv6"
	}
	return "IPv4"
}

func incrementIP(ip net.IP) {
	for i := len(ip) - 1; i >= 0; i-- {
		ip[i]++
		if ip[i] != 0 {
			break
		}
	}
}

func (c *Calculator) generateSubnets(network *net.IPNet, newPrefix int) []string {
	currentPrefix := getPrefixLength(network)
	subnetCount := 1 << (newPrefix - currentPrefix)

	subnets := make([]string, 0, subnetCount)
	currentIP := make(net.IP, len(network.IP))
	copy(currentIP, network.IP)

	isIPv6 := network.IP.To4() == nil
	increment := c.calculateSubnetIncrement(newPrefix, isIPv6)

	for i := 0; i < subnetCount; i++ {
		subnet := &net.IPNet{
			IP:   make(net.IP, len(currentIP)),
			Mask: net.CIDRMask(newPrefix, len(currentIP)*8),
		}
		copy(subnet.IP, currentIP)
		subnets = append(subnets, subnet.String())

		c.addToIP(currentIP, increment)
	}

	return subnets
}

func (c *Calculator) calculateSubnetIncrement(prefixLen int, isIPv6 bool) *big.Int {
	hostBits := 32
	if isIPv6 {
		hostBits = 128
	}
	hostBits -= prefixLen

	increment := big.NewInt(1)
	increment.Lsh(increment, uint(hostBits))
	return increment
}

func (c *Calculator) addToIP(ip net.IP, increment *big.Int) {
	ipInt := big.NewInt(0)
	ipInt.SetBytes(ip)
	ipInt.Add(ipInt, increment)

	bytes := ipInt.Bytes()

	// Pad with leading zeros if necessary
	if len(bytes) < len(ip) {
		padded := make([]byte, len(ip))
		copy(padded[len(ip)-len(bytes):], bytes)
		bytes = padded
	}

	copy(ip, bytes[len(bytes)-len(ip):])
}

func (c *Calculator) allocateSubnet(network *net.IPNet, prefixLen int, isIPv6 bool) (*net.IPNet, *net.IPNet, error) {
	if prefixLen <= getPrefixLength(network) {
		return nil, nil, fmt.Errorf("insufficient address space")
	}

	// Create the allocated subnet
	subnet := &net.IPNet{
		IP:   make(net.IP, len(network.IP)),
		Mask: net.CIDRMask(prefixLen, len(network.IP)*8),
	}
	copy(subnet.IP, network.IP)

	// Calculate remaining space
	subnetSize := c.calculateSubnetIncrement(prefixLen, isIPv6)
	remainingIP := make(net.IP, len(network.IP))
	copy(remainingIP, network.IP)
	c.addToIP(remainingIP, subnetSize)

	// Check if remaining IP is still within the original network
	if !network.Contains(remainingIP) {
		return subnet, nil, nil
	}

	// Calculate remaining network size
	remaining := &net.IPNet{
		IP:   remainingIP,
		Mask: network.Mask,
	}

	return subnet, remaining, nil
}

func (c *Calculator) calculateHostsInSubnet(subnet *net.IPNet, isIPv6 bool) uint64 {
	prefixLen := getPrefixLength(subnet)
	hostBits := 32
	if isIPv6 {
		hostBits = 128
	}
	hostBits -= prefixLen

	if hostBits > 63 {
		return ^uint64(0) // Max uint64 for very large networks
	}

	totalAddresses := uint64(1) << hostBits
	if isIPv6 {
		return totalAddresses - 1 // Subtract network address
	}
	return totalAddresses - 2 // Subtract network and broadcast
}