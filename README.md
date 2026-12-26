## tollbooth_gorestful

[go-restful](https://github.com/emicklei/go-restful) middleware for rate limiting HTTP requests.

Requires [tollbooth](https://github.com/didip/tollbooth) v9, go-restful v3 and Go 1.25 or newer.

Wrap your route function with `tollbooth_gorestful.LimitHandler`.

## Five Minutes Tutorial

```go
package resources

import (
	"github.com/didip/tollbooth/v9"
	"github.com/didip/tollbooth/v9/limiter"
	"github.com/didip/tollbooth_gorestful"
	"github.com/emicklei/go-restful/v3"
)

type User struct {
	ID    string `json:"id"`
	Email string `json:"email"`
}

func (u *User) GetUser(request *restful.Request, response *restful.Response) {
	response.WriteEntity(User{ID: request.PathParameter("id")})
}

func (u *User) Register(container *restful.Container) {
	// Create a limiter that allows 3 requests per second.
	lmt := tollbooth.NewLimiter(3, nil)

	// Pick how to find the client IP address. Defaults to RemoteAddr.
	lmt.SetIPLookup(limiter.IPLookup{
		Name:           "X-Real-IP",
		IndexFromRight: 0,
	})

	ws := new(restful.WebService)
	ws.Path("/users").Doc("Manage Users").Consumes(restful.MIME_JSON).Produces(restful.MIME_JSON)

	ws.Route(ws.GET("/{id}").To(tollbooth_gorestful.LimitHandler(u.GetUser, lmt)).
		// docs
		Doc("get a user").
		Operation("GetUser").
		Param(ws.PathParameter("id", "identifier of the user").DataType("string")).
		Writes(User{}))

	container.Add(ws)
}
```
