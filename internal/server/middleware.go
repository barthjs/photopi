package server

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	// RequestIDHeader is the header a request ID is read from and written to.
	RequestIDHeader = "X-Request-ID"
	// maxRequestIDLength limits an incoming request ID.
	maxRequestIDLength = 128
	// strictTransportSecurity keeps browsers on HTTPS for a year, without the subdomains,
	// which may belong to other services.
	strictTransportSecurity = "max-age=31536000"
)

// requestIDKey is the context key of the request ID.
type requestIDKey struct{}

// RequestID takes the request ID from the X-Request-ID header, or creates one if the header is missing or invalid,
// stores it in the request context, and returns it in the response header.
// A proxy in front of the application can set the header, so its logs and the application's logs share the same ID.
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get(RequestIDHeader)
		if !validRequestID(id) {
			id = newRequestID()
		}

		w.Header().Set(RequestIDHeader, id)
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), requestIDKey{}, id)))
	})
}

// RequestIDFromContext returns the request ID stored by RequestID, or an empty string outside of it.
func RequestIDFromContext(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey{}).(string)
	return id
}

// validRequestID accepts printable ASCII without spaces, which covers UUIDs, ULIDs,
// and proxy formats, and keeps control characters out of headers and logs.
func validRequestID(id string) bool {
	if id == "" || len(id) > maxRequestIDLength {
		return false
	}
	for i := range len(id) {
		if id[i] <= ' ' || id[i] > '~' {
			return false
		}
	}
	return true
}

// newRequestID returns 16 random bytes in hex.
func newRequestID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

// RealIP replaces RemoteAddr with the address of the client. X-Forwarded-For is only honored
// when the direct peer is one of the trusted proxies, so a client cannot spoof its address to bypass rate limits.
func RealIP(trustedProxies []*net.IPNet) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r.RemoteAddr = clientIP(r, trustedProxies)
			next.ServeHTTP(w, r)
		})
	}
}

// clientIP returns the address of the client, read from the forwarding headers only behind a trusted proxy.
func clientIP(r *http.Request, trusted []*net.IPNet) string {
	peer := r.RemoteAddr
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		peer = host
	}

	parsedPeer := net.ParseIP(peer)
	if parsedPeer == nil || !ipInNetworks(parsedPeer, trusted) {
		return peer
	}

	// A proxy may append its hop as a header line of its own, so every line counts in the order received.
	// A client can prepend any address, so the chain is read from the proxies backward,
	// and the first untrusted address is the client.
	forwarded := strings.Join(r.Header.Values("X-Forwarded-For"), ",")
	leftmost := ""
	for _, part := range slices.Backward(strings.Split(forwarded, ",")) {
		candidate := strings.TrimSpace(part)
		parsed := net.ParseIP(candidate)
		if parsed == nil {
			continue
		}
		if !ipInNetworks(parsed, trusted) {
			return candidate
		}
		leftmost = candidate
	}

	// Every valid hop is trusted: fall back to the left-most of them
	if leftmost != "" {
		return leftmost
	}
	return peer
}

// ipInNetworks reports whether ip is contained in any of the given networks.
func ipInNetworks(ip net.IP, networks []*net.IPNet) bool {
	for _, network := range networks {
		if network.Contains(ip) {
			return true
		}
	}
	return false
}

// SecurityHeadersOptions holds the policies the SecurityHeaders middleware sends.
type SecurityHeadersOptions struct {
	// ContentSecurityPolicy is the value of the Content-Security-Policy header, empty leaves the header out.
	ContentSecurityPolicy string
	// PermissionsPolicy is the value of the Permissions-Policy header, empty leaves the header out.
	PermissionsPolicy string
	// WebSocketSources adds ws:// and wss:// of the request host to the connect-src directive of the policy,
	// since older browsers do not match websockets with 'self'.
	WebSocketSources bool
}

// SecurityHeaders sets response headers that keep browsers from sniffing content types, embedding the response in frames,
// leaking full URLs to other origins, and sharing the browsing context or resources with other origins.
// The policies of the options are added when they are set. A request the server received over TLS
// also gets HSTS for a year, unless its host is localhost or an IP address.
func SecurityHeaders(options SecurityHeadersOptions) func(http.Handler) http.Handler {
	var directives []string
	connectIndex := -1
	for directive := range strings.SplitSeq(options.ContentSecurityPolicy, ";") {
		directive = strings.TrimSpace(directive)
		if directive == "" {
			continue
		}
		name, _, _ := strings.Cut(directive, " ")
		if strings.EqualFold(name, "connect-src") {
			connectIndex = len(directives)
		}
		directives = append(directives, directive)
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := w.Header()
			header.Set("Cross-Origin-Opener-Policy", "same-origin")
			header.Set("Cross-Origin-Resource-Policy", "same-origin")
			header.Set("Referrer-Policy", "strict-origin-when-cross-origin")
			header.Set("X-Content-Type-Options", "nosniff")
			// Browsers that predate frame-ancestors in the policy still honor this header
			header.Set("X-Frame-Options", "DENY")

			if options.ContentSecurityPolicy != "" {
				policy := options.ContentSecurityPolicy
				if options.WebSocketSources && connectIndex >= 0 && validHost(r.Host) {
					policy = withWebSocketSources(directives, connectIndex, r.Host)
				}
				header.Set("Content-Security-Policy", policy)
			}
			if options.PermissionsPolicy != "" {
				header.Set("Permissions-Policy", options.PermissionsPolicy)
			}
			if r.TLS != nil && namedHost(r.Host) {
				header.Set("Strict-Transport-Security", strictTransportSecurity)
			}

			next.ServeHTTP(w, r)
		})
	}
}

// namedHost reports whether the host of a request is a domain name other than localhost.
// Browsers apply HSTS to every port of a host, so a header for localhost or an address of the local network
// would force HTTPS on every other service there.
func namedHost(host string) bool {
	if name, _, err := net.SplitHostPort(host); err == nil {
		host = name
	}
	host = strings.ToLower(strings.Trim(host, "[]"))
	if host == "" || net.ParseIP(host) != nil {
		return false
	}
	return host != "localhost" && !strings.HasSuffix(host, ".localhost")
}

// validHost accepts a host name or IP address with an optional port,
// so a forged Host header cannot add directives or sources to the policy.
func validHost(host string) bool {
	if host == "" {
		return false
	}
	for i := range len(host) {
		c := host[i]
		isAlphanumeric := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
		if !isAlphanumeric && !strings.ContainsRune(".-:[]", rune(c)) {
			return false
		}
	}
	return true
}

// withWebSocketSources returns the policy with the websocket origins of host appended to the connect-src directive.
func withWebSocketSources(directives []string, connectIndex int, host string) string {
	extended := slices.Clone(directives)
	extended[connectIndex] += " ws://" + host + " wss://" + host
	return strings.Join(extended, "; ")
}

// Default CORS settings, used when CORSOptions leaves them empty.
var (
	defaultCORSMethods = []string{http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete}
	defaultCORSHeaders = []string{"Accept", "Authorization", "Content-Type", RequestIDHeader}
)

// defaultCORSMaxAge is how long browsers may cache a preflight answer.
const defaultCORSMaxAge = 10 * time.Minute

// CORSOptions holds the settings of the CORS middleware. Without allowed origins, CORS stays off.
type CORSOptions struct {
	// AllowedOrigins are exact origins, or "*" for any origin, which browsers reject together with AllowCredentials.
	AllowedOrigins []string
	// AllowCredentials lets browsers send cookies and authorization headers cross-origin.
	AllowCredentials bool
	// AllowedMethods defaults to the common methods of a JSON API.
	AllowedMethods []string
	// AllowedHeaders defaults to the headers a JSON API client sends, including the request ID.
	AllowedHeaders []string
	// ExposedHeaders are response headers scripts may read.
	ExposedHeaders []string
	// MaxAge defaults to 10 minutes.
	MaxAge time.Duration
}

// CORS answers preflight requests and adds the CORS headers to requests from allowed origins.
// Requests from other origins pass through without CORS headers, so the browser blocks reading the response.
func CORS(options CORSOptions) func(http.Handler) http.Handler {
	if len(options.AllowedOrigins) == 0 {
		return func(next http.Handler) http.Handler { return next }
	}

	anyOrigin := slices.Contains(options.AllowedOrigins, "*") && !options.AllowCredentials
	methods := strings.Join(orDefault(options.AllowedMethods, defaultCORSMethods), ", ")
	headers := strings.Join(orDefault(options.AllowedHeaders, defaultCORSHeaders), ", ")
	exposed := strings.Join(append([]string{RequestIDHeader, "RateLimit-Limit", "RateLimit-Remaining", "RateLimit-Reset", "Retry-After"}, options.ExposedHeaders...), ", ")
	maxAge := options.MaxAge
	if maxAge <= 0 {
		maxAge = defaultCORSMaxAge
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			if origin == "" {
				next.ServeHTTP(w, r)
				return
			}

			w.Header().Add("Vary", "Origin")
			if !anyOrigin && !slices.Contains(options.AllowedOrigins, origin) {
				next.ServeHTTP(w, r)
				return
			}

			if anyOrigin {
				w.Header().Set("Access-Control-Allow-Origin", "*")
			} else {
				w.Header().Set("Access-Control-Allow-Origin", origin)
			}
			if options.AllowCredentials {
				w.Header().Set("Access-Control-Allow-Credentials", "true")
			}

			if r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != "" {
				w.Header().Add("Vary", "Access-Control-Request-Method")
				w.Header().Add("Vary", "Access-Control-Request-Headers")
				w.Header().Set("Access-Control-Allow-Methods", methods)
				w.Header().Set("Access-Control-Allow-Headers", headers)
				w.Header().Set("Access-Control-Max-Age", strconv.Itoa(int(maxAge.Seconds())))
				w.WriteHeader(http.StatusNoContent)
				return
			}

			w.Header().Set("Access-Control-Expose-Headers", exposed)
			next.ServeHTTP(w, r)
		})
	}
}

// orDefault returns values, or fallback if values is empty.
func orDefault(values, fallback []string) []string {
	if len(values) == 0 {
		return fallback
	}
	return values
}

// CrossOriginOptions holds the settings of the CrossOrigin middleware.
type CrossOriginOptions struct {
	// TrustedOrigins may send state-changing requests from another origin, where "*" is never trusted.
	TrustedOrigins []string
	// Deny answers a rejected request and defaults to a plain 403 Forbidden.
	Deny http.Handler
}

// CrossOrigin rejects the state-changing requests a browser marks as cross-origin, unless their origin is trusted,
// and lets requests without these headers pass, since they cannot carry the session of a browser.
func CrossOrigin(options CrossOriginOptions) func(http.Handler) http.Handler {
	protection := http.NewCrossOriginProtection()
	for _, origin := range options.TrustedOrigins {
		// A rejected origin such as "*" stays untrusted, so it never exempts a request
		_ = protection.AddTrustedOrigin(origin)
	}
	if options.Deny != nil {
		protection.SetDenyHandler(options.Deny)
	}

	return protection.Handler
}
