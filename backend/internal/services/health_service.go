package services

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/EliasLd/nerdy-link-manager/internal/repositories"
)

// Engine tuning: one check runs at most these concurrent requests, gives a
// host at least this much air between two requests, and never waits on a
// single link longer than the client timeout.
const (
	checkWorkers  = 8
	hostSpacing   = time.Second
	checkTimeout  = 10 * time.Second
	redirectLimit = 10
	sweepGrace    = time.Minute
)

// Sentinel errors reported by the URL guards and the redirect policy.
var (
	errBadURL           = errors.New("link is not a fetchable http(s) URL")
	errInternalHost     = errors.New("link points into the private network space")
	errTooManyRedirects = errors.New("too many redirects")
	errBlockedRedirect  = errors.New("redirect to a forbidden host")
)

// RunCounts is what a check run reports back to the caller.
type RunCounts struct {
	Checked int64 `json:"checked"`
	Alive   int64 `json:"alive"`
	Dead    int64 `json:"dead"`
}

type HealthService struct {
	repo   repositories.HealthRepository
	client *http.Client
}

func NewHealthService(repo repositories.HealthRepository) *HealthService {
	client := &http.Client{
		Timeout: checkTimeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			// Every hop must pass the host guard too, or a public page
			// could bounce the checker into the private network
			if err := isFetchableURL(req.URL); err != nil {
				return fmt.Errorf("%w: %s", errBlockedRedirect, req.URL.Host)
			}
			if len(via) >= redirectLimit {
				return fmt.Errorf("%w (limit %d)", errTooManyRedirects, redirectLimit)
			}
			return nil
		},
	}

	return &HealthService{repo: repo, client: client}
}

// RunOnce checks the links of one user (userID nil: everyone) and overwrites
// each link's health columns as its result comes in.
func (s *HealthService) RunOnce(ctx context.Context, userID *int64) (RunCounts, error) {
	links, err := s.repo.LinksToCheck(ctx, userID)
	if err != nil {
		return RunCounts{}, err
	}

	hosts := newHostQueues()
	pool := make(chan struct{}, checkWorkers)

	counts := RunCounts{}
	var mu sync.Mutex
	var firstErr error

	var wg sync.WaitGroup
	for _, link := range links {
		wg.Add(1)

		go func(ref repositories.LinkRef) {
			defer wg.Done()

			// Reserve the host slot first (it spaces same-host requests),
			// then a global pool slot
			if err := hosts.wait(ctx, ref.URL); err != nil {
				mu.Lock()
				if firstErr == nil {
					firstErr = err
				}
				mu.Unlock()
				return
			}
			select {
			case pool <- struct{}{}:
			case <-ctx.Done():
				return
			}
			defer func() { <-pool }()

			status := s.checkURL(ctx, ref.URL)

			if err := s.repo.SaveResult(ctx, ref.ID, status); err != nil {
				mu.Lock()
				if firstErr == nil {
					firstErr = err
				}
				mu.Unlock()
				return
			}

			mu.Lock()
			counts.Checked++
			if isLinkAlive(status) {
				counts.Alive++
			} else {
				counts.Dead++
			}
			mu.Unlock()
		}(link)
	}
	wg.Wait()

	return counts, firstErr
}

// RunSweeps checks every user's links on a fixed interval, after a short
// grace so a freshly started server gets to boot first.
func (s *HealthService) RunSweeps(ctx context.Context, interval time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(sweepGrace):
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			// A failed sweep must not kill the loop; state simply stays
			// stale until the next tick
			if _, err := s.RunOnce(ctx, nil); err != nil {
				log.Printf("[WARN] health sweep: %v", err)
			}
		}
	}
}

// checkURL fetches only the status line and returns a short status string:
// the HTTP code when a server answered, or a failure name when it did not.
func (s *HealthService) checkURL(ctx context.Context, rawURL string) string {
	if err := isFetchableURLString(rawURL); err != nil {
		return classifyGuardError(err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return "badurl"
	}
	req.Header.Set("User-Agent", "nerdy-link-manager")

	resp, err := s.client.Do(req)
	if err != nil {
		return classifyCheckError(err)
	}
	defer resp.Body.Close() // closed unread: only the status line matters

	return strconv.Itoa(resp.StatusCode)
}

// isLinkAlive reads a stored status: links are alive when a server answered
// with a 2xx or 3xx code.
func isLinkAlive(status string) bool {
	code, err := strconv.Atoi(status)
	return err == nil && code >= 200 && code <= 399
}

// hostQueues spaces out requests to the same host: each host reserves one
// slot every hostSpacing, in call order, so several links on the same
// server (common after imports) do not hammer it at once.
type hostQueues struct {
	mu   sync.Mutex
	next map[string]time.Time
}

func newHostQueues() *hostQueues {
	return &hostQueues{next: make(map[string]time.Time)}
}

// wait parks the caller until its host slot arrives.
func (h *hostQueues) wait(ctx context.Context, rawURL string) error {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("host wait on %q: %w", rawURL, err)
	}

	h.mu.Lock()
	host := strings.ToLower(parsed.Hostname())
	now := time.Now()
	start := h.next[host]
	if start.Before(now) {
		start = now
	}
	h.next[host] = start.Add(hostSpacing)
	h.mu.Unlock()

	delay := start.Sub(now)
	if delay <= 0 {
		return nil
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()

	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// isFetchableURLString is the entry-point wrapper for raw link URLs.
func isFetchableURLString(rawURL string) error {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("%w: %v", errBadURL, err)
	}
	return isFetchableURL(parsed)
}

// isFetchableURL guards against fetching into the private network space,
// both for the link itself and (via the redirect policy) for every hop.
// Hostnames are judged by their visible name only - no DNS rebind
// re-resolution - an accepted limitation for a self-hosted manager.
func isFetchableURL(u *url.URL) error {
	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return errBadURL
	}

	host := strings.ToLower(u.Hostname())
	host = strings.TrimSuffix(host, ".") // root-dot FQDNs
	if host == "" {
		return errBadURL
	}

	if host == "localhost" ||
		strings.HasSuffix(host, ".localhost") ||
		strings.HasSuffix(host, ".local") ||
		strings.HasSuffix(host, ".lan") ||
		strings.HasSuffix(host, ".internal") {
		return errInternalHost
	}

	if ip := net.ParseIP(host); ip != nil && isPrivateIP(ip) {
		return errInternalHost
	}

	return nil
}

// isPrivateIP covers loopback, the RFC1918 privates, link-local and
// unique-local ranges, plus the broadcast and unspecified addresses.
func isPrivateIP(ip net.IP) bool {
	if v4 := ip.To4(); v4 != nil {
		return v4.IsLoopback() || v4.IsPrivate() || v4.IsLinkLocalUnicast() || v4.Equal(net.IPv4bcast) || v4.IsUnspecified()
	}
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified()
}

// classifyGuardError maps the static URL guards to their status names.
func classifyGuardError(err error) string {
	if errors.Is(err, errInternalHost) {
		return "blocked"
	}
	return "badurl"
}

// classifyCheckError maps a failed request to a short failure name.
func classifyCheckError(err error) string {
	if errors.Is(err, errBlockedRedirect) {
		return "blocked"
	}
	if errors.Is(err, errTooManyRedirects) {
		return "redirects"
	}

	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		return "dns"
	}

	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return "timeout"
	}

	if errors.Is(err, syscall.ECONNREFUSED) {
		return "refused"
	}

	var certErr *tls.CertificateVerificationError
	if errors.As(err, &certErr) || strings.Contains(strings.ToLower(err.Error()), "certificate") {
		return "ssl"
	}

	return "error"
}
