// Package tollbooth_gorestful provides rate-limiting middleware for go-restful.
package tollbooth_gorestful

import (
	"github.com/didip/tollbooth/v9"
	"github.com/didip/tollbooth/v9/limiter"
	"github.com/emicklei/go-restful/v3"
)

// LimitHandler wraps handler so that requests are rate-limited with lmt.
func LimitHandler(handler restful.RouteFunction, lmt *limiter.Limiter) restful.RouteFunction {
	return func(request *restful.Request, response *restful.Response) {
		httpError := tollbooth.LimitByRequest(lmt, response, request.Request)
		if httpError == nil {
			handler(request, response)
			return
		}

		lmt.ExecOnLimitReached(response, request.Request)
		if lmt.GetOverrideDefaultResponseWriter() {
			return
		}
		response.Header().Add("Content-Type", lmt.GetMessageContentType())
		response.WriteErrorString(httpError.StatusCode, httpError.Message)
	}
}
