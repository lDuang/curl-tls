# curl-tls

A curl-like HTTP client with uTLSClientHello fingerprint support.

## Features

- HTTP/HTTPS requests with curl-compatible flags
- TLS fingerprinting using Chrome browser signatures
- HTTP/2 support via ALPN negotiation
- Custom headers and request body support

## Usage

```bash
go run main.go [options] <url>
```

### Options

| Flag | Description |
|------|-------------|
| `-X METHOD` | HTTP method (default: GET) |
| `-H HEADER` | Add header (format: `Name: Value`) |
| `-d DATA` | Request body |
| `-A AGENT` | User-Agent string |
| `-k` | Skip TLS verification (default: true) |
| `-I` | Show response headers only |
| `-i` | Include response headers |
| `-v` | Verbose output |

## Dependencies

- `github.com/refraction-networking/utls` - TLS fingerprinting
- `golang.org/x/net` - HTTP/2 support

## Build

```bash
go build -o curl-tls main.go
```
