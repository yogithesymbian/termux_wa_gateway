package main

import (
	"bufio"
	"context"
	"log"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"time"
)

// The prebuilt Android binary has cgo disabled. Go's built-in resolver reads
// /etc/resolv.conf, which Android does not provide, and otherwise tries a DNS
// server on localhost. Termux keeps its resolver configuration under $PREFIX.
func configureAndroidDNS() {
	if runtime.GOOS != "android" {
		return
	}

	servers := parseDNSAddresses(strings.FieldsFunc(os.Getenv("WAGW_DNS_SERVERS"), func(r rune) bool {
		return r == ',' || r == ' ' || r == '\t'
	}))
	if len(servers) == 0 {
		prefix := getenv("PREFIX", "/data/data/com.termux/files/usr")
		servers = readTermuxDNS(filepath.Join(prefix, "etc", "resolv.conf"))
	}
	if len(servers) == 0 {
		servers = []string{"1.1.1.1", "8.8.8.8"}
		log.Printf("Termux DNS configuration not found; using public DNS servers")
	}

	var nextServer atomic.Uint64
	dialer := &net.Dialer{Timeout: 5 * time.Second}
	net.DefaultResolver = &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
			server := servers[(nextServer.Add(1)-1)%uint64(len(servers))]
			return dialer.DialContext(ctx, network, net.JoinHostPort(server, "53"))
		},
	}
	log.Printf("Android DNS servers: %s", strings.Join(servers, ", "))
}

func readTermuxDNS(path string) []string {
	file, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer file.Close()

	var candidates []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) >= 2 && fields[0] == "nameserver" {
			candidates = append(candidates, fields[1])
		}
	}
	return parseDNSAddresses(candidates)
}

func parseDNSAddresses(candidates []string) []string {
	servers := make([]string, 0, len(candidates))
	seen := make(map[string]bool, len(candidates))
	for _, candidate := range candidates {
		ip, err := netip.ParseAddr(strings.TrimSpace(candidate))
		if err != nil || ip.IsUnspecified() || seen[ip.String()] {
			continue
		}
		servers = append(servers, ip.String())
		seen[ip.String()] = true
	}
	return servers
}
