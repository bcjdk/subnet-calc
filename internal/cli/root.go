package cli

import (
	"fmt"
	"strconv"
	"strings"

	"subnet-calc/internal/calculator"

	"github.com/spf13/cobra"
)

var (
	calc      = calculator.New()
	formatter = calculator.NewFormatter()

	// Global flags
	outputFormat string
	ipv6         bool
	verbose      bool
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "subnet-calc [CIDR]",
	Short: "IP Subnet Calculator - Calculate, split, and analyze IPv4/IPv6 networks",
	Long: `A comprehensive IP subnet calculator supporting IPv4/IPv6, CIDR calculations,
subnet splitting, and multiple output formats.

Examples:
  subnet-calc 192.168.1.0/24
  subnet-calc 192.168.1.0/24 --split /26
  subnet-calc --overlap 10.0.1.0/24,10.0.2.0/24
  subnet-calc --vlsm 192.168.0.0/16 --hosts 500,200,100,50
  subnet-calc --calc-hosts 100`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		// Handle different operation modes
		if cmd.Flags().Changed("overlap") {
			return handleOverlapCheck(cmd)
		}

		if cmd.Flags().Changed("calc-hosts") {
			return handleHostCalculation(cmd)
		}

		if cmd.Flags().Changed("vlsm") {
			return handleVLSM(cmd)
		}

		if len(args) == 0 {
			return cmd.Help()
		}

		return handleSubnetInfo(cmd, args[0])
	},
}

func handleSubnetInfo(cmd *cobra.Command, cidr string) error {
	info, err := calc.CalculateSubnetInfo(cidr, ipv6)
	if err != nil {
		return err
	}

	data := &calculator.OutputData{
		SubnetInfo: info,
	}

	// Handle subnet splitting
	if cmd.Flags().Changed("split") {
		splitPrefix, _ := cmd.Flags().GetString("split")
		subnets, err := calc.SplitSubnet(cidr, splitPrefix, ipv6)
		if err != nil {
			return err
		}
		data.Subnets = subnets
	}

	return outputResult(data)
}

func handleOverlapCheck(cmd *cobra.Command) error {
	overlapStr, _ := cmd.Flags().GetString("overlap")
	networks := strings.Split(overlapStr, ",")
	if len(networks) != 2 {
		return fmt.Errorf("overlap check requires exactly 2 networks separated by comma")
	}

	overlaps, err := calc.CheckOverlap(strings.TrimSpace(networks[0]), strings.TrimSpace(networks[1]))
	if err != nil {
		return err
	}

	data := &calculator.OutputData{
		Overlaps: &overlaps,
	}

	return outputResult(data)
}

func handleHostCalculation(cmd *cobra.Command) error {
	hostCount, _ := cmd.Flags().GetInt("calc-hosts")
	prefixLen, totalAddrs, err := calc.CalculateSubnetForHosts(hostCount, ipv6)
	if err != nil {
		return err
	}

	networkType := "IPv4"
	if ipv6 {
		networkType = "IPv6"
	}

	data := &calculator.OutputData{
		HostsRequired:  &hostCount,
		PrefixLength:   &prefixLen,
		TotalAddresses: &totalAddrs,
		NetworkType:    &networkType,
	}

	return outputResult(data)
}

func handleVLSM(cmd *cobra.Command) error {
	vlsmNetwork, _ := cmd.Flags().GetString("vlsm")
	hostsStr, _ := cmd.Flags().GetString("hosts")

	if vlsmNetwork == "" || hostsStr == "" {
		return fmt.Errorf("VLSM calculation requires both --vlsm and --hosts flags")
	}

	// Parse host requirements
	hostParts := strings.Split(hostsStr, ",")
	hostRequirements := make([]int, len(hostParts))
	for i, hostStr := range hostParts {
		hosts, err := strconv.Atoi(strings.TrimSpace(hostStr))
		if err != nil {
			return fmt.Errorf("invalid host count '%s': %v", hostStr, err)
		}
		hostRequirements[i] = hosts
	}

	allocations, err := calc.VLSMCalculate(vlsmNetwork, hostRequirements)
	if err != nil {
		return err
	}

	data := &calculator.OutputData{
		VLSMAllocations: allocations,
	}

	return outputResult(data)
}

func outputResult(data *calculator.OutputData) error {
	var format calculator.OutputFormat

	switch outputFormat {
	case "json":
		format = calculator.FormatJSON
	case "table":
		format = calculator.FormatTable
	default:
		format = calculator.FormatText
	}

	result, err := formatter.Format(data, format)
	if err != nil {
		return err
	}

	fmt.Println(result)
	return nil
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	// Output format flags
	rootCmd.PersistentFlags().StringVarP(&outputFormat, "format", "f", "text", "Output format (text, json, table)")
	rootCmd.PersistentFlags().BoolVar(&ipv6, "ipv6", false, "Force IPv6 mode")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "Verbose output")

	// Operation flags
	rootCmd.Flags().StringP("split", "s", "", "Split into smaller subnets (e.g., /26)")
	rootCmd.Flags().String("overlap", "", "Check if two networks overlap (comma-separated)")
	rootCmd.Flags().Int("calc-hosts", 0, "Calculate subnet size for given host count")
	rootCmd.Flags().String("vlsm", "", "VLSM calculation: base network")
	rootCmd.Flags().String("hosts", "", "VLSM host requirements (comma-separated)")

	// Legacy aliases for compatibility
	rootCmd.Flags().BoolP("table", "t", false, "Output as formatted table")
	rootCmd.Flags().BoolP("json", "j", false, "Output as JSON")

	// Handle legacy flags
	rootCmd.PreRunE = func(cmd *cobra.Command, args []string) error {
		if table, _ := cmd.Flags().GetBool("table"); table {
			outputFormat = "table"
		}
		if jsonFlag, _ := cmd.Flags().GetBool("json"); jsonFlag {
			outputFormat = "json"
		}
		return nil
	}
}