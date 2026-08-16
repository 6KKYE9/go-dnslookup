package main

import (
	"context"
	"flag"
	"fmt"
	"net"
	"os"
	"strings"
	"time"
)

func main() {
	typ := flag.String("type", "A", "查询类型: A/AAAA/CNAME/MX/TXT/NS")
	server := flag.String("server", "", "指定 DNS 服务器，如 8.8.8.8:53")
	timeout := flag.Duration("timeout", 5*time.Second, "超时")
	flag.Parse()

	host := flag.Arg(0)
	if host == "" {
		fmt.Println("用法: go-dnslookup [-type A] [-server 8.8.8.8:53] example.com")
		os.Exit(2)
	}

	r := &net.Resolver{}
	if *server != "" {
		r = &net.Resolver{
			Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
				d := net.Dialer{Timeout: *timeout}
				return d.DialContext(ctx, "udp", *server)
			},
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()

	switch strings.ToUpper(*typ) {
	case "A":
		lookupOne(ctx, r, "A", func() ([]string, error) {
			addrs, err := r.LookupIP(ctx, "ip4", host)
			return ipsToStrings(addrs), err
		})
	case "AAAA":
		lookupOne(ctx, r, "AAAA", func() ([]string, error) {
			addrs, err := r.LookupIP(ctx, "ip6", host)
			return ipsToStrings(addrs), err
		})
	case "CNAME":
		lookupOne(ctx, r, "CNAME", func() ([]string, error) {
			cname, err := r.LookupCNAME(ctx, host)
			if err != nil {
				return nil, err
			}
			return []string{cname}, nil
		})
	case "MX":
		lookupOne(ctx, r, "MX", func() ([]string, error) {
			mx, err := r.LookupMX(ctx, host)
			if err != nil {
				return nil, err
			}
			out := make([]string, 0, len(mx))
			for _, m := range mx {
				out = append(out, fmt.Sprintf("%d %s", m.Pref, m.Host))
			}
			return out, nil
		})
	case "TXT":
		lookupOne(ctx, r, "TXT", func() ([]string, error) {
			return r.LookupTXT(ctx, host)
		})
	case "NS":
		lookupOne(ctx, r, "NS", func() ([]string, error) {
			ns, err := r.LookupNS(ctx, host)
			if err != nil {
				return nil, err
			}
			out := make([]string, 0, len(ns))
			for _, n := range ns {
				out = append(out, n.Host)
			}
			return out, nil
		})
	default:
		fmt.Fprintf(os.Stderr, "不支持的类型 %q\n", *typ)
		os.Exit(2)
	}
}

func lookupOne(ctx context.Context, r *net.Resolver, label string, fn func() ([]string, error)) {
	res, err := fn()
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s 查询失败: %v\n", label, err)
		os.Exit(1)
	}
	for _, line := range res {
		fmt.Println(line)
	}
}

func ipsToStrings(addrs []net.IP) []string {
	out := make([]string, 0, len(addrs))
	for _, a := range addrs {
		out = append(out, a.String())
	}
	return out
}
