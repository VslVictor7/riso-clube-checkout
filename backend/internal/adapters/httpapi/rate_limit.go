package httpapi

import (
	"math"
	"net/http"
	"net/netip"
	"reflect"
	"strconv"
	"sync"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"golang.org/x/time/rate"
)

const (
	maxRateLimitIPs = 4096
	rateLimitIdle   = 5 * time.Minute
	rateLimitSweep  = time.Minute
)

type ipBucket struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

// ponytail: cotas locais a um processo; use armazenamento compartilhado se houver réplicas.
type ipRateLimit struct {
	mu        sync.Mutex
	buckets   map[netip.Addr]ipBucket
	refill    rate.Limit
	burst     int
	nextSweep time.Time
}

func newIPRateLimit(interval time.Duration, burst int) *ipRateLimit {
	return &ipRateLimit{
		buckets: make(map[netip.Addr]ipBucket),
		refill:  rate.Every(interval),
		burst:   burst,
	}
}

// take retorna zero se a requisição for permitida ou a espera em segundos.
func (l *ipRateLimit) take(ip netip.Addr) int {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	if !now.Before(l.nextSweep) {
		for key, bucket := range l.buckets {
			if now.Sub(bucket.lastSeen) >= rateLimitIdle {
				delete(l.buckets, key)
			}
		}
		l.nextSweep = now.Add(rateLimitSweep)
	}

	bucket, exists := l.buckets[ip]
	if !exists {
		if len(l.buckets) >= maxRateLimitIPs {
			return int(rateLimitSweep / time.Second)
		}
		bucket.limiter = rate.NewLimiter(l.refill, l.burst)
	}
	bucket.lastSeen = now
	l.buckets[ip] = bucket
	if bucket.limiter.AllowN(now, 1) {
		return 0
	}
	return max(1, int(math.Ceil((1-bucket.limiter.TokensAt(now))/float64(l.refill))))
}

func configureRateLimits(api *huma.Group, trustedProxyIP netip.Addr) {
	general := newIPRateLimit(500*time.Millisecond, 30)
	sensitive := map[string]*ipRateLimit{
		"login":          newIPRateLimit(10*time.Second, 5),
		"createPayment":  newIPRateLimit(10*time.Second, 4),
		"refreshPayment": newIPRateLimit(5*time.Second, 5),
	}

	schema := api.OpenAPI().Components.Schemas.Schema(reflect.TypeFor[huma.ErrorModel](), true, "Error")
	api.UseSimpleModifier(func(op *huma.Operation) {
		op.Responses["429"] = &huma.Response{
			Description: "Limite de requisições atingido. Aguarde o tempo indicado antes de tentar novamente.",
			Headers: map[string]*huma.Header{
				"Retry-After": {Description: "Tempo de espera em segundos.", Schema: &huma.Schema{Type: huma.TypeInteger}},
			},
			Content: map[string]*huma.MediaType{"application/problem+json": {Schema: schema}},
		}
	})
	api.UseMiddleware(func(ctx huma.Context, next func(huma.Context)) {
		request, _ := humago.Unwrap(ctx)
		ip := clientIP(request, trustedProxyIP)
		retryAfter := general.take(ip)
		if limit := sensitive[ctx.Operation().OperationID]; retryAfter == 0 && limit != nil {
			retryAfter = limit.take(ip)
		}
		if retryAfter > 0 {
			ctx.SetHeader("Cache-Control", "no-store")
			ctx.SetHeader("Retry-After", strconv.Itoa(retryAfter))
			_ = huma.WriteErr(api, ctx, http.StatusTooManyRequests, "Muitas requisições. Aguarde antes de tentar novamente.")
			return
		}
		next(ctx)
	})
}
