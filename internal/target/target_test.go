package target

import (
	"reflect"
	"testing"
)

func TestParsePorts(t *testing.T) {
	t.Parallel()

	ports, err := ParsePorts("80,443,11434,1000-1002")
	if err != nil {
		t.Fatalf("ParsePorts() error = %v", err)
	}
	want := []int{80, 443, 1000, 1001, 1002, 11434}
	if !reflect.DeepEqual(ports, want) {
		t.Fatalf("ParsePorts() = %v, want %v", ports, want)
	}
}

func TestParsePortsInvalid(t *testing.T) {
	t.Parallel()

	if _, err := ParsePorts("70000"); err == nil {
		t.Fatalf("expected error for invalid port")
	}
	if _, err := ParsePorts("3000-2000"); err == nil {
		t.Fatalf("expected error for invalid range")
	}
}

func TestExpandCIDR(t *testing.T) {
	t.Parallel()

	ips, err := ExpandCIDR("192.168.10.0/30")
	if err != nil {
		t.Fatalf("ExpandCIDR() error = %v", err)
	}

	want := []string{"192.168.10.1", "192.168.10.2"}
	if !reflect.DeepEqual(ips, want) {
		t.Fatalf("ExpandCIDR() = %v, want %v", ips, want)
	}
}
