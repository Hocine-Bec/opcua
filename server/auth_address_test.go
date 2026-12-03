package server_test

import (
	"context"
	"net"
	"strings"
	"testing"

	"github.com/Hocine-Bec/opcua/client"
	"github.com/Hocine-Bec/opcua/ua"
)

// The address-aware sign-in func gets the client's address: a user name
// sign-in reports the address the client connected from, with its port.
func TestUserNameSignInGetsTheClientAddress(t *testing.T) {
	ctx := context.Background()
	lastSignInAddr.Store("")
	ch, err := client.Dial(ctx, endpointURL,
		client.WithSecurityPolicyURI(ua.SecurityPolicyURINone, ua.MessageSecurityModeNone),
		client.WithInsecureSkipVerify(),
		client.WithUserNameIdentity("root", "secret"),
	)
	if err != nil {
		t.Fatalf("sign in: %v", err)
	}
	defer func() { _ = ch.Close(ctx) }()

	addr, _ := lastSignInAddr.Load().(string)
	host, port, err := net.SplitHostPort(addr)
	if err != nil || port == "" || port == "0" {
		t.Fatalf("address %q: want host:port", addr)
	}
	if zone := strings.IndexByte(host, '%'); zone >= 0 {
		host = host[:zone] // an IPv6 link-local address carries its card
	}
	ip := net.ParseIP(host)
	if ip == nil {
		t.Fatalf("address %q: want an IP address", addr)
	}
	// The endpoint uses this machine's name, so the client connects from one
	// of this machine's own addresses.
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range addrs {
		if n, ok := a.(*net.IPNet); ok && n.IP.Equal(ip) {
			return
		}
	}
	t.Errorf("address %q: not one of this machine's addresses", addr)
}
