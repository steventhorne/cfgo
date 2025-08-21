package util

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

type result struct {
	ip  net.IP
	err error
}

// Get returns your public IP as a string (IPv4 or IPv6).
// It fires 3 providers in parallel, returns the first valid response,
// and cancels the rest.
func Get(ctx context.Context) (string, error) {
	endpoints := []string{
		"https://api.ipify.org",
		"https://icanhazip.com",
		"https://ipinfo.io/ip",
	}

	// Cancel the rest once one succeeds.
	raceCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	// Buffered so late senders don't block if we've already returned.
	results := make(chan result, len(endpoints))

	client := &http.Client{
		Timeout: 4 * time.Second, // per request
	}

	const ua = "public-ip-go/1.0 (+https://example.org)"

	var wg sync.WaitGroup
	wg.Add(len(endpoints))

	for _, url := range endpoints {
		go func() {
			defer wg.Done()

			req, err := http.NewRequestWithContext(raceCtx, http.MethodGet, url, nil)
			if err != nil {
				nonBlockingSend(results, result{err: err})
				return
			}
			req.Header.Set("User-Agent", ua)

			resp, err := client.Do(req)
			if err != nil {
				nonBlockingSend(results, result{err: err})
				return
			}
			defer resp.Body.Close()

			// Only a few bytes expected; cap read.
			body, err := io.ReadAll(io.LimitReader(resp.Body, 64))
			if err != nil {
				nonBlockingSend(results, result{err: err})
				return
			}

			// Some services end with a newline; some might echo text.
			s := strings.TrimSpace(string(body))
			if f := strings.Fields(s); len(f) > 0 {
				s = f[0]
			}

			ip := net.ParseIP(s)
			if ip == nil {
				nonBlockingSend(results, result{err: fmt.Errorf("invalid IP from %s: %q", url, s)})
				return
			}

			nonBlockingSend(results, result{ip: ip})
		}()
	}

	// Collect until one succeeds or all fail.
	var firstErr error
	for range endpoints {
		r := <-results
		if r.err == nil {
			cancel() // stop the others
			// Let goroutines wind down; we don't need to wait synchronously here.
			go func() { wg.Wait(); close(results) }()
			return r.ip.String(), nil
		}
		if firstErr == nil {
			firstErr = r.err
		}
	}

	wg.Wait()
	close(results)
	if firstErr == nil {
		firstErr = fmt.Errorf("all providers failed")
	}
	return "", firstErr
}

func nonBlockingSend(ch chan<- result, r result) {
	select {
	case ch <- r:
	default:
		// Channel already has enough results; drop silently.
	}
}
