package spdy

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/url"
	"testing"

	"k8s.io/client-go/rest"
)

func TestAgentDialRoutes(t *testing.T) {
	stop := errors.New("test dial")
	for _, tc := range []struct{ target, proxy, addr string }{
		{"http://cluster.example", "", "cluster.example:80"},
		{"https://cluster.example", "", "cluster.example:443"},
		{"https://cluster.example", "http://proxy.example:8080", "proxy.example:8080"},
		{"https://cluster.example", "socks5://proxy.example:1080", "proxy.example:1080"},
	} {
		t.Run(tc.target+"/"+tc.proxy, func(t *testing.T) {
			var gotAddr string
			cfg := &rest.Config{
				Dial: func(ctx context.Context, network, addr string) (net.Conn, error) {
					gotAddr = addr
					return nil, stop
				},
				Proxy: func(*http.Request) (*url.URL, error) {
					if tc.proxy == "" {
						return nil, nil
					}
					return url.Parse(tc.proxy)
				},
			}
			rt, _, err := RoundTripperFor(cfg)
			if err != nil {
				t.Fatal(err)
			}
			req, err := http.NewRequest(http.MethodPost, tc.target, nil)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := rt.RoundTrip(req); !errors.Is(err, stop) {
				t.Fatalf("got error %v, want %v", err, stop)
			}
			if gotAddr != tc.addr {
				t.Fatalf("got dial address %q, want %q", gotAddr, tc.addr)
			}
		})
	}
}
