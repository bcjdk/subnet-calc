# Subnet Calculator

A comprehensive IP subnet calculator supporting IPv4/IPv6, CIDR calculations, subnet splitting, and multiple output formats.

## Features

- **Subnet Information**: Calculate network, subnet mask, broadcast, host ranges, and usable hosts
- **Subnet Splitting**: Split networks into smaller subnets
- **Multiple Formats**: Output as text, formatted table, or JSON
- **IPv4/IPv6 Support**: Handle both IPv4 and IPv6 networks
- **VLSM Calculations**: Variable Length Subnet Masking
- **Network Overlap Detection**: Check if subnets overlap
- **Reverse Calculations**: Calculate subnet size from host requirements

## Installation

```bash
# Install from source
git clone <repository-url>
cd subnet_calc
pip install -e .

# Or install directly
pip install subnet-calc
```

## Usage

### Basic Subnet Information

```bash
# Basic subnet info
subnet-calc 192.168.1.0/24

# Output:
# Network: 192.168.1.0/24
# Subnet Mask: 255.255.255.0
# Broadcast: 192.168.1.255
# First Host: 192.168.1.1
# Last Host: 192.168.1.254
# Usable Hosts: 254
```

### Split Subnets

```bash
# Split into smaller subnets
subnet-calc 192.168.1.0/24 --split /26

# Output:
# Network: 192.168.1.0/24
# Subnet Mask: 255.255.255.0
# Broadcast: 192.168.1.255
# First Host: 192.168.1.1
# Last Host: 192.168.1.254
# Usable Hosts: 254
#
# Subnets (4 total):
#   192.168.1.0/26
#   192.168.1.64/26
#   192.168.1.128/26
#   192.168.1.192/26
```

### Output Formats

```bash
# Table format
subnet-calc 192.168.1.0/24 --table

# JSON format
subnet-calc 192.168.1.0/24 --json
```

### IPv6 Support

```bash
# IPv6 networks
subnet-calc 2001:db8::/32 --split /48
```

### Advanced Features

```bash
# Check for overlapping subnets
subnet-calc --overlap 192.168.1.0/24 192.168.1.128/25

# Calculate subnet size from host count
subnet-calc --hosts 50

# VLSM calculation
subnet-calc --vlsm 192.168.1.0/24 30,14,6,2
```

## Command Line Options

- `cidr`: Network in CIDR notation (e.g., 192.168.1.0/24)
- `-s, --split`: Split into smaller subnets (e.g., /26)
- `-t, --table`: Output as formatted table
- `-j, --json`: Output as JSON
- `--overlap`: Check if two networks overlap
- `--hosts`: Calculate subnet size for given host count
- `--vlsm`: Variable Length Subnet Masking
- `--ipv6`: Force IPv6 mode
- `-v, --verbose`: Verbose output

## Development

```bash
# Install development dependencies
pip install -e ".[dev]"

# Run tests
pytest

# Format code
black .

# Type checking
mypy .

# Linting
ruff check .
```

## Examples

### Network Planning

```bash
# Plan a network for different departments
subnet-calc --vlsm 10.0.0.0/16 500,200,100,50

# Check if existing subnets overlap
subnet-calc --overlap 10.0.1.0/24 10.0.2.0/24
```

### IPv6 Networks

```bash
# IPv6 subnet information
subnet-calc 2001:db8::/32

# Split IPv6 network
subnet-calc 2001:db8::/32 --split /48
```

## License

MIT License - see LICENSE file for details.

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Submit a pull request