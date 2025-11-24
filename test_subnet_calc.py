#!/usr/bin/env python3
"""
Test suite for subnet_calc module.
"""

import pytest
import json
from subnet_calc import (
    calculate_subnet_info,
    split_subnet,
    check_overlap,
    calculate_subnet_for_hosts,
    vlsm_calculate,
    format_output,
)


class TestCalculateSubnetInfo:
    """Test subnet information calculation."""

    def test_ipv4_basic(self):
        """Test basic IPv4 subnet calculation."""
        result = calculate_subnet_info("192.168.1.0/24")
        assert result["network"] == "192.168.1.0"
        assert result["broadcast"] == "192.168.1.255"
        assert result["first_host"] == "192.168.1.1"
        assert result["last_host"] == "192.168.1.254"
        assert result["usable_hosts"] == 254
        assert result["prefix_length"] == 24

    def test_ipv4_small_subnet(self):
        """Test IPv4 /30 subnet."""
        result = calculate_subnet_info("10.0.0.0/30")
        assert result["network"] == "10.0.0.0"
        assert result["broadcast"] == "10.0.0.3"
        assert result["first_host"] == "10.0.0.1"
        assert result["last_host"] == "10.0.0.2"
        assert result["usable_hosts"] == 2

    def test_ipv4_host_subnet(self):
        """Test IPv4 /32 subnet."""
        result = calculate_subnet_info("192.168.1.1/32")
        assert result["network"] == "192.168.1.1"
        assert result["broadcast"] == "192.168.1.1"
        assert result["first_host"] == "192.168.1.1"
        assert result["last_host"] == "192.168.1.1"
        assert result["usable_hosts"] == 0

    def test_ipv6_basic(self):
        """Test basic IPv6 subnet calculation."""
        result = calculate_subnet_info("2001:db8::/64")
        assert result["network"] == "2001:db8::"
        assert result["broadcast"] == "2001:db8::ffff:ffff:ffff:ffff"
        assert result["first_host"] == "2001:db8::1"
        assert "2001:db8::ffff:ffff:ffff:ffff" in result["last_host"]
        assert result["usable_hosts"] > 0
        assert result["prefix_length"] == 64

    def test_invalid_cidr(self):
        """Test invalid CIDR notation."""
        with pytest.raises(ValueError):
            calculate_subnet_info("invalid/24")

        with pytest.raises(ValueError):
            calculate_subnet_info("192.168.1.0/99")


class TestSplitSubnet:
    """Test subnet splitting functionality."""

    def test_split_ipv4(self):
        """Test splitting IPv4 subnet."""
        subnets = split_subnet("192.168.1.0/24", "/26")
        assert len(subnets) == 4
        assert "192.168.1.0/26" in subnets
        assert "192.168.1.64/26" in subnets
        assert "192.168.1.128/26" in subnets
        assert "192.168.1.192/26" in subnets

    def test_split_without_slash(self):
        """Test splitting with prefix without slash."""
        subnets = split_subnet("10.0.0.0/16", "24")
        assert len(subnets) == 256

    def test_invalid_split(self):
        """Test invalid split operations."""
        with pytest.raises(ValueError):
            split_subnet("192.168.1.0/24", "/20")  # Larger prefix

        with pytest.raises(ValueError):
            split_subnet("192.168.1.0/24", "/24")  # Same prefix

    def test_split_ipv6(self):
        """Test splitting IPv6 subnet."""
        subnets = split_subnet("2001:db8::/48", "/64")
        assert len(subnets) == 65536


class TestCheckOverlap:
    """Test network overlap detection."""

    def test_overlapping_networks(self):
        """Test overlapping networks."""
        assert check_overlap("192.168.1.0/24", "192.168.1.128/25") == True
        assert check_overlap("10.0.0.0/8", "10.1.0.0/16") == True

    def test_non_overlapping_networks(self):
        """Test non-overlapping networks."""
        assert check_overlap("192.168.1.0/24", "192.168.2.0/24") == False
        assert check_overlap("10.0.0.0/16", "172.16.0.0/16") == False

    def test_identical_networks(self):
        """Test identical networks."""
        assert check_overlap("192.168.1.0/24", "192.168.1.0/24") == True

    def test_ipv6_overlap(self):
        """Test IPv6 network overlap."""
        assert check_overlap("2001:db8::/32", "2001:db8:1::/48") == True
        assert check_overlap("2001:db8::/64", "2001:db9::/64") == False


class TestCalculateSubnetForHosts:
    """Test host count to subnet size calculation."""

    def test_ipv4_host_calculation(self):
        """Test IPv4 host count calculation."""
        prefix, total = calculate_subnet_for_hosts(254, False)
        assert prefix == 24
        assert total == 256

        prefix, total = calculate_subnet_for_hosts(50, False)
        assert prefix == 26
        assert total == 64

    def test_ipv6_host_calculation(self):
        """Test IPv6 host count calculation."""
        prefix, total = calculate_subnet_for_hosts(1000, True)
        assert prefix <= 118  # Should accommodate 1000 hosts

    def test_edge_cases(self):
        """Test edge cases for host calculation."""
        # Minimum hosts
        prefix, total = calculate_subnet_for_hosts(1, False)
        assert prefix == 30
        assert total == 4

        # Invalid input
        with pytest.raises(ValueError):
            calculate_subnet_for_hosts(0, False)

        with pytest.raises(ValueError):
            calculate_subnet_for_hosts(-1, False)


class TestVLSMCalculate:
    """Test VLSM calculations."""

    def test_vlsm_basic(self):
        """Test basic VLSM calculation."""
        result = vlsm_calculate("192.168.1.0/24", [100, 50, 20])
        assert len(result) == 3

        # Check that all allocations are present
        host_counts = [alloc["hosts_required"] for alloc in result]
        assert 100 in host_counts
        assert 50 in host_counts
        assert 20 in host_counts

        # Check that subnets don't overlap
        subnets = [alloc["subnet"] for alloc in result]
        for i, subnet1 in enumerate(subnets):
            for subnet2 in subnets[i+1:]:
                assert not check_overlap(subnet1, subnet2)

    def test_vlsm_insufficient_space(self):
        """Test VLSM with insufficient address space."""
        with pytest.raises(ValueError):
            vlsm_calculate("192.168.1.0/24", [300, 200])  # Too many hosts for /24


class TestFormatOutput:
    """Test output formatting."""

    def test_text_format(self):
        """Test text output format."""
        info = {
            "network": "192.168.1.0",
            "broadcast": "192.168.1.255",
            "first_host": "192.168.1.1",
            "last_host": "192.168.1.254",
            "usable_hosts": 254,
            "prefix_length": 24
        }
        result = format_output(info, output_format="text")
        assert "Network: 192.168.1.0/24" in result
        assert "Usable Hosts: 254" in result

    def test_json_format(self):
        """Test JSON output format."""
        info = {
            "network": "192.168.1.0",
            "broadcast": "192.168.1.255",
            "first_host": "192.168.1.1",
            "last_host": "192.168.1.254",
            "usable_hosts": 254,
            "prefix_length": 24
        }
        result = format_output(info, output_format="json")
        parsed = json.loads(result)
        assert parsed["network"] == "192.168.1.0"
        assert parsed["usable_hosts"] == 254

    def test_table_format(self):
        """Test table output format."""
        info = {
            "network": "192.168.1.0",
            "broadcast": "192.168.1.255",
            "first_host": "192.168.1.1",
            "last_host": "192.168.1.254",
            "usable_hosts": 254,
            "prefix_length": 24
        }
        result = format_output(info, output_format="table")
        assert "+" in result  # Table borders
        assert "Network" in result
        assert "192.168.1.0/24" in result

    def test_format_with_subnets(self):
        """Test formatting with subnet list."""
        info = {"network": "192.168.1.0", "prefix_length": 24,
                "broadcast": "192.168.1.255", "first_host": "192.168.1.1",
                "last_host": "192.168.1.254", "usable_hosts": 254}
        subnets = ["192.168.1.0/26", "192.168.1.64/26"]
        result = format_output(info, subnets=subnets, output_format="text")
        assert "Subnets (2 total):" in result
        assert "192.168.1.0/26" in result


if __name__ == "__main__":
    pytest.main([__file__])