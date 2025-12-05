package calculator

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestFormatter_FormatText(t *testing.T) {
	formatter := NewFormatter()

	tests := []struct {
		name     string
		data     *OutputData
		expected []string // Contains strings that should be present in output
	}{
		{
			name: "Subnet info text format",
			data: &OutputData{
				SubnetInfo: &SubnetInfo{
					Network:      "192.168.1.0",
					Broadcast:    "192.168.1.255",
					FirstHost:    "192.168.1.1",
					LastHost:     "192.168.1.254",
					UsableHosts:  254,
					PrefixLength: 24,
					IsIPv6:       false,
				},
			},
			expected: []string{
				"Network: 192.168.1.0/24",
				"Broadcast: 192.168.1.255",
				"Usable Hosts: 254",
			},
		},
		{
			name: "Host calculation text format",
			data: &OutputData{
				HostsRequired:  intPtr(100),
				PrefixLength:   intPtr(25),
				TotalAddresses: uint64Ptr(128),
				NetworkType:    stringPtr("IPv4"),
			},
			expected: []string{
				"For 100 hosts (IPv4): /25 (128 total addresses)",
			},
		},
		{
			name: "Overlap result text format",
			data: &OutputData{
				Overlaps: boolPtr(true),
			},
			expected: []string{
				"Networks overlap",
			},
		},
		{
			name: "VLSM allocations text format",
			data: &OutputData{
				VLSMAllocations: []VLSMAllocation{
					{
						Index:          0,
						HostsRequired:  100,
						Subnet:         "192.168.1.0/25",
						HostsAvailable: 126,
					},
					{
						Index:          1,
						HostsRequired:  50,
						Subnet:         "192.168.1.128/26",
						HostsAvailable: 62,
					},
				},
			},
			expected: []string{
				"VLSM Allocations (2 subnets)",
				"1. 192.168.1.0/25 - 100 hosts needed, 126 available",
				"2. 192.168.1.128/26 - 50 hosts needed, 62 available",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := formatter.Format(tt.data, FormatText)
			if err != nil {
				t.Errorf("Format() error = %v", err)
				return
			}

			for _, expected := range tt.expected {
				if !strings.Contains(result, expected) {
					t.Errorf("Format() result does not contain expected string '%s'\nResult:\n%s", expected, result)
				}
			}
		})
	}
}

func TestFormatter_FormatJSON(t *testing.T) {
	formatter := NewFormatter()

	data := &OutputData{
		SubnetInfo: &SubnetInfo{
			Network:      "192.168.1.0",
			Broadcast:    "192.168.1.255",
			FirstHost:    "192.168.1.1",
			LastHost:     "192.168.1.254",
			UsableHosts:  254,
			PrefixLength: 24,
			IsIPv6:       false,
		},
		Overlaps: boolPtr(false),
	}

	result, err := formatter.Format(data, FormatJSON)
	if err != nil {
		t.Errorf("Format() error = %v", err)
		return
	}

	// Verify it's valid JSON
	var parsed OutputData
	if err := json.Unmarshal([]byte(result), &parsed); err != nil {
		t.Errorf("Format() produced invalid JSON: %v", err)
		return
	}

	// Verify content
	if parsed.SubnetInfo.Network != "192.168.1.0" {
		t.Errorf("JSON parsing: Network = %v, want %v", parsed.SubnetInfo.Network, "192.168.1.0")
	}

	if *parsed.Overlaps != false {
		t.Errorf("JSON parsing: Overlaps = %v, want %v", *parsed.Overlaps, false)
	}
}

func TestFormatter_FormatTable(t *testing.T) {
	formatter := NewFormatter()

	data := &OutputData{
		SubnetInfo: &SubnetInfo{
			Network:      "192.168.1.0",
			Broadcast:    "192.168.1.255",
			FirstHost:    "192.168.1.1",
			LastHost:     "192.168.1.254",
			UsableHosts:  254,
			PrefixLength: 24,
			IsIPv6:       false,
		},
	}

	result, err := formatter.Format(data, FormatTable)
	if err != nil {
		t.Errorf("Format() error = %v", err)
		return
	}

	// Verify table formatting
	expected := []string{
		"+",        // Table borders
		"Network",  // Header
		"192.168.1.0/24", // Content
		"Usable Hosts",
		"254",
	}

	for _, exp := range expected {
		if !strings.Contains(result, exp) {
			t.Errorf("Table format does not contain expected string '%s'\nResult:\n%s", exp, result)
		}
	}
}

// Helper functions for test data
func intPtr(i int) *int {
	return &i
}

func uint64Ptr(u uint64) *uint64 {
	return &u
}

func stringPtr(s string) *string {
	return &s
}

func boolPtr(b bool) *bool {
	return &b
}