package main

import (
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	utls "github.com/refraction-networking/utls"
	"golang.org/x/net/http2"
)

func main() {
	method := flag.String("X", "GET", "HTTP method")
	header := flag.String("H", "", "Add header")
	data := flag.String("d", "", "Request body")
	userAgent := flag.String("A", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36", "User-Agent")
	insecure := flag.Bool("k", true, "Skip TLS verification")
	headersOnly := flag.Bool("I", false, "Show headers only")
	includeHeaders := flag.Bool("i", false, "Include headers")
	verbose := flag.Bool("v", false, "Verbose")
	flag.Parse()

	args := flag.Args()
	if len(args) == 0 {
		fmt.Println("Usage: main [options] <url>")
		fmt.Println("Options (curl-compatible):")
		fmt.Println("  -X METHOD   HTTP method")
		fmt.Println("  -H HEADER    Add header")
		fmt.Println("  -d DATA      Request body")
		fmt.Println("  -A AGENT     User-Agent")
		fmt.Println("  -k           Skip TLS verification")
		fmt.Println("  -s           Silent mode")
		fmt.Println("  -I           Show headers only")
		fmt.Println("  -i           Include headers")
		fmt.Println("  -v           Verbose")
		os.Exit(1)
	}

	targetURL := args[0]

	parsedURL, err := url.Parse(targetURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	host := parsedURL.Host
	if !strings.Contains(host, ":") {
		host += ":443"
	}

	if *verbose {
		fmt.Fprintf(os.Stderr, "Connecting to %s\n", host)
	}

	netConn, err := net.DialTimeout("tcp", host, 30*time.Second)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	defer netConn.Close()

	cfg := &utls.Config{
		ServerName:         parsedURL.Hostname(),
		InsecureSkipVerify: *insecure,
	}

	uConn := utls.UClient(netConn, cfg, utls.HelloChrome_Auto)
	if err := uConn.Handshake(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if *verbose {
		state := uConn.ConnectionState()
		fmt.Fprintf(os.Stderr, "Handshake OK, Protocol: %s\n", state.NegotiatedProtocol)
	}

	var body io.Reader = nil
	if *data != "" {
		body = strings.NewReader(*data)
	}


	req, err := http.NewRequest(*method, targetURL, body)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	req.Header.Set("User-Agent", *userAgent)
	req.Header.Set("Accept", "*/*")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")
	req.Header.Set("Accept-Encoding", "gzip, deflate, br")

	if *header != "" {
		parts := strings.SplitN(*header, ":", 2)
		if len(parts) == 2 {
			req.Header.Set(strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1]))
		}
	}

	state := uConn.ConnectionState()
	var resp *http.Response

	if state.NegotiatedProtocol == "h2" {
		t := &http2.Transport{}
		cc, err := t.NewClientConn(uConn)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		defer cc.Close()
		resp, err = cc.RoundTrip(req)
	} else {
		transport := &http.Transport{
			DialTLS: func(network, addr string) (net.Conn, error) {
				return uConn, nil
			},
		}
		client := &http.Client{Transport: transport}
		resp, err = client.Do(req)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	if *headersOnly || *includeHeaders {
		for k, v := range resp.Header {
			fmt.Printf("%s: %s\n", k, strings.Join(v, ", "))
		}
		fmt.Println()
	}

	if !*headersOnly {
		io.Copy(os.Stdout, resp.Body)
	}
}
