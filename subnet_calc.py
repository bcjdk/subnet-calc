#!/usr/bin/env python3
"""
IP Subnet Calculator
Usage: python subnet_calc.py <cidr> [--split /mask] [-t] [-j]
"""

import ipaddress
import argparse
import json


def calculate_subnet_info(cidr):
    """Calculate basic subnet information"""
    network = ipaddress.IPv4Network(cidr, strict=False)
    
    # Basic calculations
    network_addr = network.network_address
    broadcast_addr = network.broadcast_address
    
    # Usable host range (first and last usable IPs)
    hosts = list(network.hosts())
    if hosts:
        first_host = hosts[0] 
        last_host = hosts[-1]
        usable_hosts = len(hosts)
    else:
        # /31 or /32 networks
        first_host = network_addr
        last_host = broadcast_addr  
        usable_hosts = 0
    
    return {
        'network': str(network_addr),
        'broadcast': str(broadcast_addr),
        'first_host': str(first_host),
        'last_host': str(last_host),
        'usable_hosts': usable_hosts,
        'prefix_length': network.prefixlen
    }


def split_subnet(cidr, new_prefix):
    """Split a subnet into smaller subnets"""
    network = ipaddress.IPv4Network(cidr, strict=False)
    
    # Remove the '/' if user included it
    if new_prefix.startswith('/'):
        new_prefix = new_prefix[1:]
    
    new_prefix = int(new_prefix)
    
    if new_prefix <= network.prefixlen:
        raise ValueError(f"New prefix /{new_prefix} must be larger than current /{network.prefixlen}")
    
    # Generate subnets
    subnets = list(network.subnets(new_prefix=new_prefix))
    return [str(subnet) for subnet in subnets]


def format_output(info, subnets=None, output_format='text'):
    """Format output based on specified format"""
    if output_format == 'json':
        data = info.copy()
        if subnets:
            data['subnets'] = subnets
        return json.dumps(data, indent=2)
    
    elif output_format == 'table':
        # Calculate the width needed for the value column
        network_str = f"{info['network']}/{info['prefix_length']}"
        values = [network_str, info['broadcast'], info['first_host'], 
                 info['last_host'], str(info['usable_hosts'])]
        max_value_width = max(len(str(v)) for v in values)
        value_width = max(max_value_width, 20)  # minimum 20 chars
        
        total_width = 17 + value_width + 5  # label(15) + " | " + value + " |"
        
        output = []
        output.append("+" + "-" * (total_width - 2) + "+")
        output.append(f"| {'Network':<15} | {network_str:<{value_width}} |")
        output.append(f"| {'Broadcast':<15} | {info['broadcast']:<{value_width}} |")
        output.append(f"| {'First Host':<15} | {info['first_host']:<{value_width}} |")
        output.append(f"| {'Last Host':<15} | {info['last_host']:<{value_width}} |")
        output.append(f"| {'Usable Hosts':<15} | {info['usable_hosts']:<{value_width}} |")
        output.append("+" + "-" * (total_width - 2) + "+")
        
        if subnets:
            output.append(f"\nSubnets ({len(subnets)} total):")
            for subnet in subnets:
                output.append(f"  {subnet}")
        
        return "\n".join(output)
    
    else:  # text format
        output = []
        output.append(f"Network: {info['network']}/{info['prefix_length']}")
        output.append(f"Broadcast: {info['broadcast']}")
        output.append(f"First Host: {info['first_host']}")
        output.append(f"Last Host: {info['last_host']}")
        output.append(f"Usable Hosts: {info['usable_hosts']}")
        
        if subnets:
            output.append(f"\nSubnets ({len(subnets)} total):")
            for subnet in subnets:
                output.append(f"  {subnet}")
        
        return "\n".join(output)


def main():
    parser = argparse.ArgumentParser(description='IP Subnet Calculator')
    parser.add_argument('cidr', help='Network in CIDR notation (e.g., 192.168.1.0/24)')
    parser.add_argument('-s', '--split', help='Split into smaller subnets (e.g., /25)')
    parser.add_argument('-t', '--table', action='store_true', help='Output as formatted table')
    parser.add_argument('-j', '--json', action='store_true', help='Output as JSON')
    
    args = parser.parse_args()
    
    try:
        info = calculate_subnet_info(args.cidr)
        subnets = None
        
        # Handle subnet splitting
        if args.split:
            subnets = split_subnet(args.cidr, args.split)
        
        # Determine output format
        if args.json:
            output_format = 'json'
        elif args.table:
            output_format = 'table'
        else:
            output_format = 'text'
        
        # Generate and print output
        result = format_output(info, subnets, output_format)
        print(result)
        
    except ValueError as e:
        print(f"Error: {e}")
    except Exception as e:
        print(f"Error: {e}")


if __name__ == '__main__':
    main()