package main

import (
	"net"
	"strconv"
	"testing"
)

func TestNewRootCommandDefaults(t *testing.T) {
	command := newRootCommand()

	tests := []struct {
		name string
		want string
	}{
		{name: "host", want: defaultHost},
		{name: "port", want: strconv.Itoa(defaultPort)},
		{name: "host-key-path", want: defaultHostKeyPath},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			flag := command.Flags().Lookup(test.name)
			if flag == nil {
				t.Fatalf("expected %q flag to exist", test.name)
			}
			if flag.DefValue != test.want {
				t.Fatalf("expected %q default %q, got %q", test.name, test.want, flag.DefValue)
			}
		})
	}
}

func TestServerConfigAddress(t *testing.T) {
	tests := []struct {
		name string
		host string
		port int
		want string
	}{
		{name: "default IPv4 wildcard", host: defaultHost, port: defaultPort, want: "0.0.0.0:2222"},
		{name: "IPv4 loopback", host: "127.0.0.1", port: 22, want: "127.0.0.1:22"},
		{name: "hostname", host: "localhost", port: 2222, want: "localhost:2222"},
		{name: "empty wildcard", host: "", port: 2222, want: ":2222"},
		{name: "IPv6 loopback", host: "::1", port: 2222, want: "[::1]:2222"},
		{name: "IPv6 wildcard", host: "::", port: 2222, want: "[::]:2222"},
		{name: "IPv6 global", host: "2001:db8::1", port: 65535, want: "[2001:db8::1]:65535"},
		{name: "IPv6 zone", host: "fe80::1%eth0", port: 2222, want: "[fe80::1%eth0]:2222"},
		{name: "ephemeral port", host: "::1", port: 0, want: "[::1]:0"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			config := serverConfig{host: test.host, port: test.port}
			address := config.address()
			if address != test.want {
				t.Fatalf("address() = %q, want %q", address, test.want)
			}
			host, _, err := net.SplitHostPort(address)
			if err != nil {
				t.Fatalf("address cannot be parsed as a listen address: %v", err)
			}
			if host != test.host {
				t.Fatalf("parsed host = %q, want %q", host, test.host)
			}
		})
	}
}
