#!/usr/bin/env python3
"""
IP Subnet Calculator
A comprehensive tool for IPv4/IPv6 subnet calculations, splitting, and analysis.
"""

import ipaddress
import argparse
import json
import math
import sys
from typing import Dict, List, Optional, Any, Tuple, Union
from ipaddress import AddressValueError, NetmaskValueError, IPv4Network, IPv6Network


def calculate_subnet_info(cidr: str, force_ipv6: bool = False) -> Dict[str, Any]:
    """Calculate basic subnet information for IPv4 or IPv6 networks.

    Args:
        cidr: Network in CIDR notation (e.g., '192.168.1.0/24' or '2001:db8::/32')
        force_ipv6: Force IPv6 interpretation

    Returns:
        Dictionary containing network information

    Raises:
        ValueError: If CIDR notation is invalid
    """
    try:
        if force_ipv6 or ":" in cidr:
            network: Union[IPv4Network, IPv6Network] = ipaddress.IPv6Network(cidr, strict=False)
        else:
            network = ipaddress.IPv4Network(cidr, strict=False)
    except (AddressValueError, NetmaskValueError) as e:
        raise ValueError(f"Invalid CIDR notation '{cidr}': {e}")

    # Basic calculations
    network_addr = network.network_address
    broadcast_addr = network.broadcast_address

    # Usable host range (first and last usable IPs)
    # For IPv6, avoid generating huge host lists
    if isinstance(network, ipaddress.IPv6Network):
        if network.prefixlen == 128:
            first_host = network_addr
            last_host = broadcast_addr
            usable_hosts = 0
        else:
            first_host = network_addr + 1
            last_host = broadcast_addr
            usable_hosts = network.num_addresses - 1
    else:
        # IPv4 handling
        if network.prefixlen >= 31:
            # /31 or /32 networks - no usable hosts
            first_host = network_addr
            last_host = broadcast_addr
            usable_hosts = 0
        else:
            hosts = list(network.hosts())
            first_host = hosts[0]
            last_host = hosts[-1]
            usable_hosts = len(hosts)

    return {
        "network": str(network_addr),
        "broadcast": str(broadcast_addr),
        "first_host": str(first_host),
        "last_host": str(last_host),
        "usable_hosts": usable_hosts,
        "prefix_length": network.prefixlen,
        "subnet_mask": str(network.netmask),
    }


def split_subnet(cidr: str, new_prefix: str, force_ipv6: bool = False) -> List[str]:
    """Split a subnet into smaller subnets.

    Args:
        cidr: Network in CIDR notation
        new_prefix: New prefix length (e.g., '/26' or '26')
        force_ipv6: Force IPv6 interpretation

    Returns:
        List of subnet strings

    Raises:
        ValueError: If split is invalid
    """
    try:
        if force_ipv6 or ":" in cidr:
            network: Union[IPv4Network, IPv6Network] = ipaddress.IPv6Network(cidr, strict=False)
        else:
            network = ipaddress.IPv4Network(cidr, strict=False)
    except (AddressValueError, NetmaskValueError) as e:
        raise ValueError(f"Invalid CIDR notation '{cidr}': {e}")

    # Remove the '/' if user included it
    if new_prefix.startswith("/"):
        new_prefix = new_prefix[1:]

    new_prefix_int = int(new_prefix)

    if new_prefix_int <= network.prefixlen:
        raise ValueError(
            f"New prefix /{new_prefix_int} must be larger than current /{network.prefixlen}"
        )

    # Generate subnets
    subnets = list(network.subnets(new_prefix=new_prefix_int))
    return [str(subnet) for subnet in subnets]


def check_overlap(cidr1: str, cidr2: str) -> bool:
    """Check if two networks overlap.

    Args:
        cidr1: First network in CIDR notation
        cidr2: Second network in CIDR notation

    Returns:
        True if networks overlap, False otherwise
    """
    try:
        net1 = ipaddress.ip_network(cidr1, strict=False)
        net2 = ipaddress.ip_network(cidr2, strict=False)
        return net1.overlaps(net2)
    except (AddressValueError, NetmaskValueError) as e:
        raise ValueError(f"Invalid network specification: {e}")


def calculate_subnet_for_hosts(host_count: int, ipv6: bool = False) -> Tuple[int, int]:
    """Calculate required subnet size for given host count.

    Args:
        host_count: Number of hosts needed
        ipv6: Whether to calculate for IPv6

    Returns:
        Tuple of (prefix_length, total_addresses)
    """
    if host_count < 1:
        raise ValueError("Host count must be at least 1")

    if ipv6:
        max_prefix = 128
        if host_count > 2**64:
            raise ValueError("Host count too large for IPv6")
    else:
        max_prefix = 32
        if host_count > 2**30:
            raise ValueError("Host count too large for IPv4")

    # For IPv4, need 2 extra addresses (network + broadcast)
    # For IPv6, only network address is reserved
    required_addresses = host_count + (2 if not ipv6 else 1)

    # Find minimum prefix length
    host_bits = math.ceil(math.log2(required_addresses))
    prefix_length = max_prefix - host_bits

    return prefix_length, 2**host_bits


def vlsm_calculate(
    base_network: str, host_requirements: List[int]
) -> List[Dict[str, Any]]:
    """Variable Length Subnet Masking calculation.

    Args:
        base_network: Base network in CIDR notation
        host_requirements: List of host counts needed for each subnet

    Returns:
        List of subnet allocations
    """
    try:
        network: Union[IPv4Network, IPv6Network] = ipaddress.ip_network(base_network, strict=False)
        is_ipv6 = isinstance(network, ipaddress.IPv6Network)
    except (AddressValueError, NetmaskValueError) as e:
        raise ValueError(f"Invalid base network '{base_network}': {e}")

    # Sort requirements in descending order to allocate largest first
    sorted_reqs = sorted(enumerate(host_requirements), key=lambda x: x[1], reverse=True)

    allocations = []
    current_network = network

    for original_index, host_count in sorted_reqs:
        prefix_len, _ = calculate_subnet_for_hosts(host_count, is_ipv6)

        # Find a suitable subnet
        try:
            subnet = next(current_network.subnets(new_prefix=prefix_len))
            hosts_available = subnet.num_addresses - (2 if not is_ipv6 else 1)  # type: ignore
            allocations.append(
                {
                    "index": original_index,
                    "hosts_required": host_count,
                    "subnet": str(subnet),
                    "hosts_available": hosts_available,
                }
            )

            # Update current network to remaining space
            remaining_subnets = list(current_network.subnets(new_prefix=prefix_len))
            if len(remaining_subnets) > 1:
                # Create new network from remaining space
                next_addr = remaining_subnets[1].network_address  # type: ignore
                remaining_size = (
                    int(current_network.broadcast_address) - int(next_addr) + 1
                )
                remaining_prefix = current_network.max_prefixlen - int(
                    math.log2(remaining_size)
                )
                current_network = ipaddress.ip_network(
                    f"{next_addr}/{remaining_prefix}", strict=False
                )
            else:
                break

        except StopIteration:
            raise ValueError(
                f"Cannot allocate subnet for {host_count} hosts - insufficient address space"
            )

    # Sort back to original order
    return sorted(allocations, key=lambda x: x["index"])


def format_output(
    info: Dict[str, Any],
    subnets: Optional[List[str]] = None,
    vlsm_data: Optional[List[Dict[str, Any]]] = None,
    overlap_result: Optional[bool] = None,
    output_format: str = "text",
) -> str:
    """Format output based on specified format.

    Args:
        info: Network information dictionary
        subnets: List of subnet strings (for split operation)
        vlsm_data: VLSM calculation results
        overlap_result: Overlap check result
        output_format: Output format ('text', 'table', 'json')

    Returns:
        Formatted output string
    """
    if output_format == "json":
        data = info.copy()
        if subnets:
            data["subnets"] = subnets
        if vlsm_data:
            data["vlsm_allocations"] = vlsm_data
        if overlap_result is not None:
            data["overlaps"] = overlap_result
        return json.dumps(data, indent=2)

    elif output_format == "table":
        # Calculate the width needed for the value column
        network_str = f"{info['network']}/{info['prefix_length']}"
        values = [
            network_str,
            info["subnet_mask"],
            info["broadcast"],
            info["first_host"],
            info["last_host"],
            str(info["usable_hosts"]),
        ]
        max_value_width = max(len(str(v)) for v in values)
        value_width = max(max_value_width, 20)  # minimum 20 chars

        total_width = 17 + value_width + 5  # label(15) + " | " + value + " |"

        output = []
        output.append("+" + "-" * (total_width - 2) + "+")
        output.append(f"| {'Network':<15} | {network_str:<{value_width}} |")
        output.append(f"| {'Subnet Mask':<15} | {info['subnet_mask']:<{value_width}} |")
        output.append(f"| {'Broadcast':<15} | {info['broadcast']:<{value_width}} |")
        output.append(f"| {'First Host':<15} | {info['first_host']:<{value_width}} |")
        output.append(f"| {'Last Host':<15} | {info['last_host']:<{value_width}} |")
        output.append(
            f"| {'Usable Hosts':<15} | {info['usable_hosts']:<{value_width}} |"
        )
        output.append("+" + "-" * (total_width - 2) + "+")

        if subnets:
            output.append(f"\nSubnets ({len(subnets)} total):")
            for subnet in subnets:
                output.append(f"  {subnet}")

        if vlsm_data:
            output.append(f"\nVLSM Allocations ({len(vlsm_data)} subnets):")
            for i, alloc in enumerate(vlsm_data):
                output.append(
                    f"  {i+1}. {alloc['subnet']} - {alloc['hosts_required']} hosts needed, {alloc['hosts_available']} available"
                )

        if overlap_result is not None:
            output.append(
                f"\nOverlap Check: {'Networks overlap' if overlap_result else 'Networks do not overlap'}"
            )

        return "\n".join(output)

    else:  # text format
        output = []
        output.append(f"Network: {info['network']}/{info['prefix_length']}")
        output.append(f"Subnet Mask: {info['subnet_mask']}")
        output.append(f"Broadcast: {info['broadcast']}")
        output.append(f"First Host: {info['first_host']}")
        output.append(f"Last Host: {info['last_host']}")
        output.append(f"Usable Hosts: {info['usable_hosts']}")

        if subnets:
            output.append(f"\nSubnets ({len(subnets)} total):")
            for subnet in subnets:
                output.append(f"  {subnet}")

        if vlsm_data:
            output.append(f"\nVLSM Allocations ({len(vlsm_data)} subnets):")
            for i, alloc in enumerate(vlsm_data):
                output.append(
                    f"  {i+1}. {alloc['subnet']} - {alloc['hosts_required']} hosts needed, {alloc['hosts_available']} available"
                )

        if overlap_result is not None:
            output.append(
                f"\nOverlap Check: {'Networks overlap' if overlap_result else 'Networks do not overlap'}"
            )

        return "\n".join(output)


def main() -> None:
    """Main entry point for the subnet calculator."""
    parser = argparse.ArgumentParser(
        description="IP Subnet Calculator - Calculate, split, and analyze IPv4/IPv6 networks",
        epilog="Examples:\n"
        "  %(prog)s 192.168.1.0/24\n"
        "  %(prog)s 192.168.1.0/24 --split /26\n"
        "  %(prog)s --overlap 10.0.1.0/24 10.0.2.0/24\n"
        "  %(prog)s --vlsm 192.168.0.0/16 500,200,100,50\n"
        "  %(prog)s --hosts 100",
        formatter_class=argparse.RawDescriptionHelpFormatter,
    )
    parser.add_argument(
        "cidr", nargs="?", help="Network in CIDR notation (e.g., 192.168.1.0/24)"
    )
    parser.add_argument("-s", "--split", help="Split into smaller subnets (e.g., /25)")
    parser.add_argument(
        "-t", "--table", action="store_true", help="Output as formatted table"
    )
    parser.add_argument("-j", "--json", action="store_true", help="Output as JSON")
    parser.add_argument("--ipv6", action="store_true", help="Force IPv6 mode")
    parser.add_argument(
        "--overlap",
        nargs=2,
        metavar=("NET1", "NET2"),
        help="Check if two networks overlap",
    )
    parser.add_argument(
        "--hosts", type=int, help="Calculate subnet size for given host count"
    )
    parser.add_argument(
        "--vlsm",
        nargs=2,
        metavar=("NETWORK", "HOSTS"),
        help="VLSM calculation: network and comma-separated host counts",
    )
    parser.add_argument("-v", "--verbose", action="store_true", help="Verbose output")

    args = parser.parse_args()

    try:
        # Handle different operation modes
        if args.overlap:
            # Overlap check mode
            overlap_result = check_overlap(args.overlap[0], args.overlap[1])
            if args.json:
                result = json.dumps({"overlaps": overlap_result}, indent=2)
            else:
                result = f"Networks {'overlap' if overlap_result else 'do not overlap'}"
            print(result)
            return

        if args.hosts:
            # Host count to subnet size mode
            prefix_len, total_addrs = calculate_subnet_for_hosts(args.hosts, args.ipv6)
            if args.json:
                result = json.dumps(
                    {
                        "hosts_required": args.hosts,
                        "prefix_length": prefix_len,
                        "total_addresses": total_addrs,
                        "network_type": "IPv6" if args.ipv6 else "IPv4",
                    },
                    indent=2,
                )
            else:
                net_type = "IPv6" if args.ipv6 else "IPv4"
                result = f"For {args.hosts} hosts ({net_type}): /{prefix_len} ({total_addrs} total addresses)"
            print(result)
            return

        if args.vlsm:
            # VLSM calculation mode
            network, hosts_str = args.vlsm
            try:
                host_counts = [int(x.strip()) for x in hosts_str.split(",")]
            except ValueError:
                print("Error: Host counts must be comma-separated integers")
                sys.exit(1)

            vlsm_data = vlsm_calculate(network, host_counts)
            if args.json:
                result = json.dumps({"vlsm_allocations": vlsm_data}, indent=2)
            else:
                result = f"VLSM Allocations for {network}:\n"
                for i, alloc in enumerate(vlsm_data):
                    result += f"  {i+1}. {alloc['subnet']} - {alloc['hosts_required']} hosts needed, {alloc['hosts_available']} available\n"
            print(result.rstrip())
            return

        if not args.cidr:
            parser.print_help()
            return

        # Standard subnet information mode
        info = calculate_subnet_info(args.cidr, args.ipv6)
        subnets = None

        # Handle subnet splitting
        if args.split:
            subnets = split_subnet(args.cidr, args.split, args.ipv6)

        # Determine output format
        if args.json:
            output_format = "json"
        elif args.table:
            output_format = "table"
        else:
            output_format = "text"

        # Generate and print output
        result = format_output(info, subnets, output_format=output_format)
        print(result)

    except ValueError as e:
        print(f"Error: {e}", file=sys.stderr)
        sys.exit(1)
    except KeyboardInterrupt:
        print("\nOperation cancelled", file=sys.stderr)
        sys.exit(1)
    except Exception as e:
        print(f"Unexpected error: {e}", file=sys.stderr)
        if args.verbose if "args" in locals() else False:
            import traceback

            traceback.print_exc()
        sys.exit(1)


if __name__ == "__main__":
    main()
