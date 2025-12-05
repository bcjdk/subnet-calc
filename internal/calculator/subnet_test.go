package calculator

import (
	"testing"
)

func TestCalculateSubnetInfo(t *testing.T) {
	calc := New()

	tests := []struct {
		name      string
		cidr      string
		forceIPv6 bool
		wantErr   bool
		expected  SubnetInfo
	}{
		{
			name:      "IPv4 basic /24",
			cidr:      "192.168.1.0/24",
			forceIPv6: false,
			wantErr:   false,
			expected: SubnetInfo{
				Network:      "192.168.1.0",
				Broadcast:    "192.168.1.255",
				FirstHost:    "192.168.1.1",
				LastHost:     "192.168.1.254",
				UsableHosts:  254,
				PrefixLength: 24,
				IsIPv6:       false,
			},
		},
		{
			name:      "IPv4 small /30",
			cidr:      "10.0.0.0/30",
			forceIPv6: false,
			wantErr:   false,
			expected: SubnetInfo{
				Network:      "10.0.0.0",
				Broadcast:    "10.0.0.3",
				FirstHost:    "10.0.0.1",
				LastHost:     "10.0.0.2",
				UsableHosts:  2,
				PrefixLength: 30,
				IsIPv6:       false,
			},
		},
		{
			name:      "IPv4 host /32",
			cidr:      "192.168.1.1/32",
			forceIPv6: false,
			wantErr:   false,
			expected: SubnetInfo{
				Network:      "192.168.1.1",
				Broadcast:    "192.168.1.1",
				FirstHost:    "192.168.1.1",
				LastHost:     "192.168.1.1",
				UsableHosts:  0,
				PrefixLength: 32,
				IsIPv6:       false,
			},
		},
		{
			name:      "IPv6 basic /64",
			cidr:      "2001:db8::/64",
			forceIPv6: false,
			wantErr:   false,
			expected: SubnetInfo{
				Network:      "2001:db8::",
				Broadcast:    "2001:db8::ffff:ffff:ffff:ffff",
				FirstHost:    "2001:db8::1",
				LastHost:     "2001:db8::ffff:ffff:ffff:ffff",
				UsableHosts:  18446744073709551615, // 2^64 - 1
				PrefixLength: 64,
				IsIPv6:       true,
			},
		},
		{
			name:    "Invalid CIDR",
			cidr:    "invalid/24",
			wantErr: true,
		},
		{
			name:    "Invalid prefix",
			cidr:    "192.168.1.0/99",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := calc.CalculateSubnetInfo(tt.cidr, tt.forceIPv6)

			if tt.wantErr {
				if err == nil {
					t.Errorf("CalculateSubnetInfo() expected error, got none")
				}
				return
			}

			if err != nil {
				t.Errorf("CalculateSubnetInfo() error = %v", err)
				return
			}

			if result.Network != tt.expected.Network {
				t.Errorf("Network = %v, want %v", result.Network, tt.expected.Network)
			}
			if result.Broadcast != tt.expected.Broadcast {
				t.Errorf("Broadcast = %v, want %v", result.Broadcast, tt.expected.Broadcast)
			}
			if result.FirstHost != tt.expected.FirstHost {
				t.Errorf("FirstHost = %v, want %v", result.FirstHost, tt.expected.FirstHost)
			}
			if result.LastHost != tt.expected.LastHost {
				t.Errorf("LastHost = %v, want %v", result.LastHost, tt.expected.LastHost)
			}
			if result.UsableHosts != tt.expected.UsableHosts {
				t.Errorf("UsableHosts = %v, want %v", result.UsableHosts, tt.expected.UsableHosts)
			}
			if result.PrefixLength != tt.expected.PrefixLength {
				t.Errorf("PrefixLength = %v, want %v", result.PrefixLength, tt.expected.PrefixLength)
			}
			if result.IsIPv6 != tt.expected.IsIPv6 {
				t.Errorf("IsIPv6 = %v, want %v", result.IsIPv6, tt.expected.IsIPv6)
			}
		})
	}
}

func TestSplitSubnet(t *testing.T) {
	calc := New()

	tests := []struct {
		name         string
		cidr         string
		newPrefix    string
		forceIPv6    bool
		wantErr      bool
		expectedLen  int
		expectedSubs []string
	}{
		{
			name:        "IPv4 /24 to /26",
			cidr:        "192.168.1.0/24",
			newPrefix:   "/26",
			forceIPv6:   false,
			wantErr:     false,
			expectedLen: 4,
			expectedSubs: []string{
				"192.168.1.0/26",
				"192.168.1.64/26",
				"192.168.1.128/26",
				"192.168.1.192/26",
			},
		},
		{
			name:        "IPv4 /16 to 24 (without slash)",
			cidr:        "10.0.0.0/16",
			newPrefix:   "24",
			forceIPv6:   false,
			wantErr:     false,
			expectedLen: 256,
		},
		{
			name:      "Invalid split - larger prefix",
			cidr:      "192.168.1.0/24",
			newPrefix: "/20",
			wantErr:   true,
		},
		{
			name:      "Invalid split - same prefix",
			cidr:      "192.168.1.0/24",
			newPrefix: "/24",
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := calc.SplitSubnet(tt.cidr, tt.newPrefix, tt.forceIPv6)

			if tt.wantErr {
				if err == nil {
					t.Errorf("SplitSubnet() expected error, got none")
				}
				return
			}

			if err != nil {
				t.Errorf("SplitSubnet() error = %v", err)
				return
			}

			if len(result) != tt.expectedLen {
				t.Errorf("SplitSubnet() returned %d subnets, want %d", len(result), tt.expectedLen)
			}

			if tt.expectedSubs != nil {
				for i, expected := range tt.expectedSubs {
					if i >= len(result) || result[i] != expected {
						t.Errorf("SplitSubnet()[%d] = %v, want %v", i, result[i], expected)
					}
				}
			}
		})
	}
}

func TestCheckOverlap(t *testing.T) {
	calc := New()

	tests := []struct {
		name     string
		cidr1    string
		cidr2    string
		expected bool
		wantErr  bool
	}{
		{
			name:     "Overlapping networks",
			cidr1:    "192.168.1.0/24",
			cidr2:    "192.168.1.128/25",
			expected: true,
			wantErr:  false,
		},
		{
			name:     "Overlapping networks - large contains small",
			cidr1:    "10.0.0.0/8",
			cidr2:    "10.1.0.0/16",
			expected: true,
			wantErr:  false,
		},
		{
			name:     "Non-overlapping networks",
			cidr1:    "192.168.1.0/24",
			cidr2:    "192.168.2.0/24",
			expected: false,
			wantErr:  false,
		},
		{
			name:     "Non-overlapping different classes",
			cidr1:    "10.0.0.0/16",
			cidr2:    "172.16.0.0/16",
			expected: false,
			wantErr:  false,
		},
		{
			name:     "Identical networks",
			cidr1:    "192.168.1.0/24",
			cidr2:    "192.168.1.0/24",
			expected: true,
			wantErr:  false,
		},
		{
			name:     "IPv6 overlap",
			cidr1:    "2001:db8::/32",
			cidr2:    "2001:db8:1::/48",
			expected: true,
			wantErr:  false,
		},
		{
			name:     "IPv6 no overlap",
			cidr1:    "2001:db8::/64",
			cidr2:    "2001:db9::/64",
			expected: false,
			wantErr:  false,
		},
		{
			name:    "Invalid first network",
			cidr1:   "invalid/24",
			cidr2:   "192.168.1.0/24",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := calc.CheckOverlap(tt.cidr1, tt.cidr2)

			if tt.wantErr {
				if err == nil {
					t.Errorf("CheckOverlap() expected error, got none")
				}
				return
			}

			if err != nil {
				t.Errorf("CheckOverlap() error = %v", err)
				return
			}

			if result != tt.expected {
				t.Errorf("CheckOverlap() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestCalculateSubnetForHosts(t *testing.T) {
	calc := New()

	tests := []struct {
		name            string
		hostCount       int
		ipv6            bool
		expectedPrefix  int
		expectedTotal   uint64
		wantErr         bool
	}{
		{
			name:           "IPv4 254 hosts",
			hostCount:      254,
			ipv6:           false,
			expectedPrefix: 24,
			expectedTotal:  256,
			wantErr:        false,
		},
		{
			name:           "IPv4 50 hosts",
			hostCount:      50,
			ipv6:           false,
			expectedPrefix: 26,
			expectedTotal:  64,
			wantErr:        false,
		},
		{
			name:           "IPv4 minimum 1 host",
			hostCount:      1,
			ipv6:           false,
			expectedPrefix: 30,
			expectedTotal:  4,
			wantErr:        false,
		},
		{
			name:      "IPv4 zero hosts",
			hostCount: 0,
			ipv6:      false,
			wantErr:   true,
		},
		{
			name:      "IPv4 negative hosts",
			hostCount: -1,
			ipv6:      false,
			wantErr:   true,
		},
		{
			name:           "IPv6 1000 hosts",
			hostCount:      1000,
			ipv6:           true,
			expectedPrefix: 118, // 128 - 10 (2^10 = 1024)
			expectedTotal:  1024,
			wantErr:        false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			prefix, total, err := calc.CalculateSubnetForHosts(tt.hostCount, tt.ipv6)

			if tt.wantErr {
				if err == nil {
					t.Errorf("CalculateSubnetForHosts() expected error, got none")
				}
				return
			}

			if err != nil {
				t.Errorf("CalculateSubnetForHosts() error = %v", err)
				return
			}

			if prefix != tt.expectedPrefix {
				t.Errorf("CalculateSubnetForHosts() prefix = %v, want %v", prefix, tt.expectedPrefix)
			}

			if total != tt.expectedTotal {
				t.Errorf("CalculateSubnetForHosts() total = %v, want %v", total, tt.expectedTotal)
			}
		})
	}
}

func TestVLSMCalculate(t *testing.T) {
	calc := New()

	tests := []struct {
		name             string
		baseNetwork      string
		hostRequirements []int
		wantErr          bool
		expectedCount    int
	}{
		{
			name:             "Basic VLSM",
			baseNetwork:      "192.168.1.0/24",
			hostRequirements: []int{100, 50, 20},
			wantErr:          false,
			expectedCount:    3,
		},
		{
			name:             "Insufficient space",
			baseNetwork:      "192.168.1.0/24",
			hostRequirements: []int{300, 200},
			wantErr:          true,
		},
		{
			name:        "Invalid base network",
			baseNetwork: "invalid/24",
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := calc.VLSMCalculate(tt.baseNetwork, tt.hostRequirements)

			if tt.wantErr {
				if err == nil {
					t.Errorf("VLSMCalculate() expected error, got none")
				}
				return
			}

			if err != nil {
				t.Errorf("VLSMCalculate() error = %v", err)
				return
			}

			if len(result) != tt.expectedCount {
				t.Errorf("VLSMCalculate() returned %d allocations, want %d", len(result), tt.expectedCount)
			}

			// Verify that all original requirements are present
			if !tt.wantErr {
				hostCounts := make(map[int]bool)
				for _, alloc := range result {
					hostCounts[alloc.HostsRequired] = true
				}

				for _, required := range tt.hostRequirements {
					if !hostCounts[required] {
						t.Errorf("VLSMCalculate() missing allocation for %d hosts", required)
					}
				}

				// Verify no overlaps
				for i, alloc1 := range result {
					for j, alloc2 := range result[i+1:] {
						overlaps, err := calc.CheckOverlap(alloc1.Subnet, alloc2.Subnet)
						if err != nil {
							t.Errorf("VLSMCalculate() overlap check failed: %v", err)
						}
						if overlaps {
							t.Errorf("VLSMCalculate() subnets %d and %d overlap: %s vs %s",
								i, i+j+1, alloc1.Subnet, alloc2.Subnet)
						}
					}
				}
			}
		})
	}
}