# Subnet Calculator (Go Version)

A comprehensive IP subnet calculator supporting IPv4/IPv6, CIDR calculations, subnet splitting, and multiple output formats. This is a Go port of the original Python implementation.

## Features

- **IPv4 and IPv6 Support**: Calculate subnet information (including subnet mask) for both IPv4 and IPv6 networks
- **Subnet Splitting**: Split networks into smaller subnets with specified prefix lengths
- **Overlap Detection**: Check if two networks overlap
- **Host Calculation**: Calculate required subnet size for a given number of hosts
- **VLSM (Variable Length Subnet Masking)**: Efficiently allocate subnets based on host requirements
- **Multiple Output Formats**: Text, JSON, and formatted table output
- **CLI Interface**: Comprehensive command-line interface with intuitive flags

## Installation

### From Source

```bash
# Clone the repository
git clone <repository-url>
cd subnet-calc

# Build the binary
make build

# Or install directly
make install
```

### Using Go

```bash
go install github.com/your-org/subnet-calc@latest
```

## Usage

### Basic Subnet Information

```bash
# IPv4 subnet
subnet-calc 192.168.1.0/24

# IPv6 subnet
subnet-calc 2001:db8::/64

# Force IPv6 interpretation
subnet-calc ::1/128 --ipv6
```

### Subnet Splitting

```bash
# Split /24 into /26 subnets
subnet-calc 192.168.1.0/24 --split /26

# Split /16 into /24 subnets
subnet-calc 10.0.0.0/16 --split 24
```

### Overlap Detection

```bash
# Check if two networks overlap
subnet-calc --overlap "192.168.1.0/24,192.168.1.128/25"
```

### Host Count Calculation

```bash
# Calculate subnet size for 100 hosts (IPv4)
subnet-calc --calc-hosts 100

# Calculate subnet size for 1000 hosts (IPv6)
subnet-calc --calc-hosts 1000 --ipv6
```

### VLSM (Variable Length Subnet Masking)

```bash
# Allocate subnets for different host requirements
subnet-calc --vlsm "192.168.0.0/16" --hosts "500,200,100,50"
```

### Output Formats

```bash
# Default text output
subnet-calc 192.168.1.0/24

# JSON output
subnet-calc 192.168.1.0/24 --format json

# Table output
subnet-calc 192.168.1.0/24 --format table

# Legacy flags (for compatibility)
subnet-calc 192.168.1.0/24 --json
subnet-calc 192.168.1.0/24 --table
```

## Examples

### Basic IPv4 Network

```bash
$ subnet-calc 192.168.1.0/24
Network: 192.168.1.0/24
Subnet Mask: 255.255.255.0
Broadcast: 192.168.1.255
First Host: 192.168.1.1
Last Host: 192.168.1.254
Usable Hosts: 254
```

### Subnet Splitting

```bash
$ subnet-calc 192.168.1.0/24 --split /26
Network: 192.168.1.0/24
Subnet Mask: 255.255.255.0
Broadcast: 192.168.1.255
First Host: 192.168.1.1
Last Host: 192.168.1.254
Usable Hosts: 254

Subnets (4 total):
  192.168.1.0/26
  192.168.1.64/26
  192.168.1.128/26
  192.168.1.192/26
```

### VLSM Allocation

```bash
$ subnet-calc --vlsm "192.168.0.0/16" --hosts "500,200,100,50"
VLSM Allocations (4 subnets):
  1. 192.168.0.0/23 - 500 hosts needed, 510 available
  2. 192.168.2.0/24 - 200 hosts needed, 254 available
  3. 192.168.3.0/25 - 100 hosts needed, 126 available
  4. 192.168.3.128/26 - 50 hosts needed, 62 available
```

### JSON Output

```bash
$ subnet-calc 192.168.1.0/24 --format json
{
  "subnet_info": {
    "network": "192.168.1.0",
    "broadcast": "192.168.1.255",
    "first_host": "192.168.1.1",
    "last_host": "192.168.1.254",
    "usable_hosts": 254,
    "prefix_length": 24,
    "subnet_mask": "255.255.255.0",
    "is_ipv6": false
  }
}
```

## Command Reference

### Global Flags

- `--format, -f`: Output format (text, json, table) [default: text]
- `--ipv6`: Force IPv6 mode
- `--verbose, -v`: Verbose output
- `--help, -h`: Show help

### Commands

- `subnet-calc [CIDR]`: Calculate basic subnet information
- `--split, -s [PREFIX]`: Split subnet into smaller subnets
- `--overlap [NET1,NET2]`: Check if two networks overlap
- `--calc-hosts [COUNT]`: Calculate subnet size for host count
- `--vlsm [NETWORK] --hosts [COUNTS]`: Perform VLSM calculation

### Legacy Compatibility

For compatibility with the Python version:
- `--table, -t`: Output as formatted table (same as --format table)
- `--json, -j`: Output as JSON (same as --format json)

## Development

### Prerequisites

- Go 1.21 or later
- Make (optional, for using Makefile targets)

### Building

```bash
# Format, vet, test, and build
make

# Build only
make build

# Build for multiple platforms
make build-all

# Run tests
make test

# Run tests with coverage
make test-coverage

# Run linter (requires golangci-lint)
make lint
```

### Project Structure

```
├── main.go                     # Application entry point
├── go.mod                      # Go module definition
├── internal/
│   ├── calculator/             # Core calculation logic
│   │   ├── types.go           # Data types and structures
│   │   ├── subnet.go          # Subnet calculation functions
│   │   ├── formatter.go       # Output formatting
│   │   ├── subnet_test.go     # Core logic tests
│   │   └── formatter_test.go  # Formatter tests
│   └── cli/                   # Command-line interface
│       └── root.go           # CLI commands and flags
├── bin/                       # Build output directory
├── Makefile.go               # Build automation
└── README.go.md             # This file
```

### Running Tests

```bash
# Run all tests
make test

# Run tests with race detection
make test-race

# Run tests with coverage report
make test-coverage

# Run benchmarks
make bench
```

### Code Quality

```bash
# Format code
make fmt

# Run static analysis
make vet

# Run linter (requires golangci-lint)
make lint

# Clean up dependencies
make tidy
```

## Performance

The Go version offers significant performance improvements over the Python implementation:

- **Memory Efficiency**: Lower memory footprint, especially for large subnet calculations
- **Speed**: Faster execution for all operations, particularly VLSM calculations
- **Concurrency**: Built-in support for concurrent operations (future enhancement)
- **Binary Distribution**: Single binary with no runtime dependencies

## Compatibility

This Go implementation maintains full compatibility with the Python version:

- Same CLI interface and flags
- Identical calculation results
- Compatible output formats
- Same error handling and validation

## License

MIT License - see LICENSE file for details.

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests for new functionality
5. Run the test suite: `make test`
6. Submit a pull request

## Comparison with Python Version

| Feature | Python | Go |
|---------|--------|-----|
| IPv4/IPv6 Support | ✅ | ✅ |
| Subnet Splitting | ✅ | ✅ |
| Overlap Detection | ✅ | ✅ |
| VLSM Calculation | ✅ | ✅ |
| Multiple Output Formats | ✅ | ✅ |
| Performance | Moderate | High |
| Memory Usage | Higher | Lower |
| Binary Size | N/A (requires Python) | ~8MB |
| Startup Time | Slower | Faster |
| Dependencies | Python + libraries | None (static binary) |