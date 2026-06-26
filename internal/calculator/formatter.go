package calculator

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/olekukonko/tablewriter"
)

// OutputFormat represents different output format types
type OutputFormat int

const (
	FormatText OutputFormat = iota
	FormatJSON
	FormatTable
)

// Formatter handles output formatting
type Formatter struct{}

// NewFormatter creates a new Formatter instance
func NewFormatter() *Formatter {
	return &Formatter{}
}

// Format formats the output data according to the specified format
func (f *Formatter) Format(data *OutputData, format OutputFormat) (string, error) {
	switch format {
	case FormatJSON:
		return f.formatJSON(data)
	case FormatTable:
		return f.formatTable(data)
	default:
		return f.formatText(data)
	}
}

func (f *Formatter) formatJSON(data *OutputData) (string, error) {
	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal JSON: %v", err)
	}
	return string(jsonData), nil
}

func (f *Formatter) formatText(data *OutputData) (string, error) {
	var output strings.Builder

	// Subnet information
	if data.SubnetInfo != nil {
		info := data.SubnetInfo
		output.WriteString(fmt.Sprintf("Network: %s/%d\n", info.Network, info.PrefixLength))
		output.WriteString(fmt.Sprintf("Subnet Mask: %s\n", info.SubnetMask))
		output.WriteString(fmt.Sprintf("Broadcast: %s\n", info.Broadcast))
		output.WriteString(fmt.Sprintf("First Host: %s\n", info.FirstHost))
		output.WriteString(fmt.Sprintf("Last Host: %s\n", info.LastHost))
		output.WriteString(fmt.Sprintf("Usable Hosts: %d\n", info.UsableHosts))
	}

	// Host calculation result
	if data.HostsRequired != nil && data.PrefixLength != nil && data.TotalAddresses != nil && data.NetworkType != nil {
		output.WriteString(fmt.Sprintf("For %d hosts (%s): /%d (%d total addresses)\n",
			*data.HostsRequired, *data.NetworkType, *data.PrefixLength, *data.TotalAddresses))
	}

	// Subnets
	if len(data.Subnets) > 0 {
		output.WriteString(fmt.Sprintf("\nSubnets (%d total):\n", len(data.Subnets)))
		for _, subnet := range data.Subnets {
			output.WriteString(fmt.Sprintf("  %s\n", subnet))
		}
	}

	// VLSM allocations
	if len(data.VLSMAllocations) > 0 {
		output.WriteString(fmt.Sprintf("\nVLSM Allocations (%d subnets):\n", len(data.VLSMAllocations)))
		for i, alloc := range data.VLSMAllocations {
			output.WriteString(fmt.Sprintf("  %d. %s - %d hosts needed, %d available\n",
				i+1, alloc.Subnet, alloc.HostsRequired, alloc.HostsAvailable))
		}
	}

	// Overlap result
	if data.Overlaps != nil {
		if *data.Overlaps {
			output.WriteString("\nOverlap Check: Networks overlap\n")
		} else {
			output.WriteString("\nOverlap Check: Networks do not overlap\n")
		}
	}

	result := output.String()
	return strings.TrimSuffix(result, "\n"), nil
}

func (f *Formatter) formatTable(data *OutputData) (string, error) {
	var output strings.Builder

	// Subnet information table
	if data.SubnetInfo != nil {
		info := data.SubnetInfo

		tableData := [][]string{
			{"Network", fmt.Sprintf("%s/%d", info.Network, info.PrefixLength)},
			{"Subnet Mask", info.SubnetMask},
			{"Broadcast", info.Broadcast},
			{"First Host", info.FirstHost},
			{"Last Host", info.LastHost},
			{"Usable Hosts", fmt.Sprintf("%d", info.UsableHosts)},
		}

		output.WriteString(f.createTable([]string{"Property", "Value"}, tableData))
	}

	// Host calculation result
	if data.HostsRequired != nil && data.PrefixLength != nil && data.TotalAddresses != nil && data.NetworkType != nil {
		output.WriteString(fmt.Sprintf("For %d hosts (%s): /%d (%d total addresses)\n",
			*data.HostsRequired, *data.NetworkType, *data.PrefixLength, *data.TotalAddresses))
	}

	// Subnets
	if len(data.Subnets) > 0 {
		output.WriteString(fmt.Sprintf("\nSubnets (%d total):\n", len(data.Subnets)))
		for _, subnet := range data.Subnets {
			output.WriteString(fmt.Sprintf("  %s\n", subnet))
		}
	}

	// VLSM allocations table
	if len(data.VLSMAllocations) > 0 {
		output.WriteString(fmt.Sprintf("\nVLSM Allocations (%d subnets):\n", len(data.VLSMAllocations)))

		vlsmData := make([][]string, len(data.VLSMAllocations))
		for i, alloc := range data.VLSMAllocations {
			vlsmData[i] = []string{
				fmt.Sprintf("%d", i+1),
				alloc.Subnet,
				fmt.Sprintf("%d", alloc.HostsRequired),
				fmt.Sprintf("%d", alloc.HostsAvailable),
			}
		}

		output.WriteString(f.createTable(
			[]string{"#", "Subnet", "Hosts Needed", "Hosts Available"},
			vlsmData,
		))
	}

	// Overlap result
	if data.Overlaps != nil {
		if *data.Overlaps {
			output.WriteString("\nOverlap Check: Networks overlap\n")
		} else {
			output.WriteString("\nOverlap Check: Networks do not overlap\n")
		}
	}

	result := output.String()
	return strings.TrimSuffix(result, "\n"), nil
}

func (f *Formatter) createTable(headers []string, data [][]string) string {
	var output strings.Builder

	table := tablewriter.NewWriter(&output)
	table.SetHeader(headers)
	table.SetBorder(true)
	table.SetRowLine(true)

	for _, row := range data {
		table.Append(row)
	}

	table.Render()
	return output.String()
}