package httpapi

import (
	"crypto/rand"
	"log/slog"
	"mime"
	"net/http"
	"net/netip"
	"regexp"
	"time"

	"riso-clube-checkout/internal/requestlog"
)

var cloudflareRay = regexp.MustCompile(`^[[:xdigit:]]{16}-[A-Z]{3}$`)

func accessLog(logger *slog.Logger, trustedProxyIP netip.Addr, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		id := rand.Text()
		w.Header().Set("X-Request-ID", id)
		r = r.WithContext(requestlog.WithID(r.Context(), id))

		writer := &statusWriter{ResponseWriter: w}
		next.ServeHTTP(writer, r)
		if writer.status == 0 {
			writer.status = http.StatusOK
		}

		fields := []slog.Attr{
			slog.String("request_id", id),
			slog.String("method", r.Method),
			slog.String("route", r.Pattern),
			slog.Int("status", writer.status),
			slog.Int64("duration_ms", time.Since(start).Milliseconds()),
		}
		if ip := clientIP(r, trustedProxyIP); ip.IsValid() {
			fields = append(fields, slog.String("client_ip", ip.String()))
		}
		// Retém apenas o tipo de mídia, sem parâmetros enviados pelo cliente.
		if mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err == nil {
			fields = append(fields, slog.String("request_content_type", mediaType))
		}
		if mediaType, _, err := mime.ParseMediaType(w.Header().Get("Content-Type")); err == nil {
			fields = append(fields, slog.String("response_content_type", mediaType))
		}
		if ray := r.Header.Get("CF-Ray"); cloudflareRay.MatchString(ray) {
			fields = append(fields, slog.String("cf_ray", ray))
		}
		logger.LogAttrs(r.Context(), slog.LevelInfo, "http.request", fields...)
	})
}

func clientIP(r *http.Request, trustedProxyIP netip.Addr) netip.Addr {
	remote, err := netip.ParseAddrPort(r.RemoteAddr)
	if err != nil {
		return netip.Addr{}
	}
	peer := remote.Addr().Unmap().WithZone("")
	if peer == trustedProxyIP.Unmap() {
		if forwarded := r.Header.Values("CF-Connecting-IP"); len(forwarded) == 1 {
			if ip, err := netip.ParseAddr(forwarded[0]); err == nil && ip.Zone() == "" {
				return ip.Unmap()
			}
		}
	}
	return peer
}

// statusWriter observa o primeiro status final, inclusive o 200 implícito de Write.
type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	if w.status == 0 && (status >= 200 || status == http.StatusSwitchingProtocols) {
		w.status = status
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *statusWriter) Write(body []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.ResponseWriter.Write(body)
}

// Unwrap preserva o acesso do http.ResponseController ao writer original.
func (w *statusWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}
