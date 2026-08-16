package main

import (
	"net"
	"testing"
)

func TestIpsToStrings(t *testing.T) {
	in := []net.IP{net.ParseIP("127.0.0.1"), net.ParseIP("::1")}
	out := ipsToStrings(in)
	if len(out) != 2 || out[0] != "127.0.0.1" || out[1] != "::1" {
		t.Fatalf("转换不对: %v", out)
	}
}

func TestIpsToStringsEmpty(t *testing.T) {
	if got := ipsToStrings(nil); len(got) != 0 {
		t.Fatalf("空输入应返回空切片，实际 %v", got)
	}
}
