package calculator

// SubnetInfo represents information about a subnet
type SubnetInfo struct {
	Network      string `json:"network"`
	Broadcast    string `json:"broadcast"`
	FirstHost    string `json:"first_host"`
	LastHost     string `json:"last_host"`
	UsableHosts  uint64 `json:"usable_hosts"`
	PrefixLength int    `json:"prefix_length"`
	SubnetMask   string `json:"subnet_mask"`
	IsIPv6       bool   `json:"is_ipv6"`
}

// VLSMAllocation represents a VLSM subnet allocation
type VLSMAllocation struct {
	Index           int    `json:"index"`
	HostsRequired   int    `json:"hosts_required"`
	Subnet          string `json:"subnet"`
	HostsAvailable  uint64 `json:"hosts_available"`
}

// OutputData represents all possible output data
type OutputData struct {
	SubnetInfo       *SubnetInfo       `json:"subnet_info,omitempty"`
	Subnets         []string          `json:"subnets,omitempty"`
	VLSMAllocations []VLSMAllocation  `json:"vlsm_allocations,omitempty"`
	Overlaps        *bool             `json:"overlaps,omitempty"`
	HostsRequired   *int              `json:"hosts_required,omitempty"`
	PrefixLength    *int              `json:"prefix_length,omitempty"`
	TotalAddresses  *uint64           `json:"total_addresses,omitempty"`
	NetworkType     *string           `json:"network_type,omitempty"`
}

// Calculator provides subnet calculation functionality
type Calculator struct{}

// New creates a new Calculator instance
func New() *Calculator {
	return &Calculator{}
}