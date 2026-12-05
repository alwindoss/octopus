package hello

import (
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func ShowHelloPage(r *web.Request) *web.Response {
	return inertia.Render("HelloPage", inertia.Props{
		"currentTime": time.Now().String(),
	})
}
