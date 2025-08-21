package middlewares

import (
	"fmt"
	"net/http"
	"strconv"

	"dim.io/webhook/webhook-openapi-server/api/dtos"
	"dim.io/webhook/webhook-openapi-server/internal/contexts"
	"github.com/emicklei/go-restful/v3"
	"github.com/go-redis/redis_rate/v10"
	"go.uber.org/zap"
)

type RateLimit struct {
	logger  *zap.Logger
	limiter *redis_rate.Limiter
}

func NewRateLimit(logger *zap.Logger, limiter *redis_rate.Limiter) *RateLimit {
	return &RateLimit{
		logger,
		limiter,
	}
}

func (m *RateLimit) Handle(req *restful.Request, resp *restful.Response, chain *restful.FilterChain) {
	app := contexts.AppFrom(req.Request.Context())
	if app == nil {
		chain.ProcessFilter(req, resp)
		return
	}

	if app.Ratelimit == 0 {
		chain.ProcessFilter(req, resp)
		return
	}

	res, err := m.limiter.Allow(req.Request.Context(), fmt.Sprintf("webhooks:ratelimit:%s", app.Id), redis_rate.PerSecond(int(app.Ratelimit)))
	if err != nil {
		m.logger.Sugar().Errorf("error invoke redis_rate ratelimit: %v\n", err)

		// Rate limiting module error, fallback to allow request
		chain.ProcessFilter(req, resp)
		return
	}

	resp.AddHeader("X-RateLimit-Limit", strconv.FormatInt(int64(app.Ratelimit), 10))
	resp.AddHeader("X-RateLmit-Remaining", strconv.FormatInt(int64(res.Remaining), 10))
	resp.AddHeader("X-RateLimit-Delay", strconv.FormatInt(res.RetryAfter.Milliseconds(), 10))

	if res.Allowed <= 0 {
		resp.WriteHeaderAndEntity(
			http.StatusTooManyRequests,
			dtos.HttpErrorOut{
				Code:   http.StatusText(http.StatusTooManyRequests),
				Detail: "API rate limit exceeded.",
			},
		)
		return
	}

	chain.ProcessFilter(req, resp)
}
