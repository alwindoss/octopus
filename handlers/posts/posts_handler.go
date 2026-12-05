package posts

import (
	"go.laravel.com/web"
)

func Index(r *web.Request) *web.Response {
	return web.Text("Posts/Index")
}

func Create(r *web.Request) *web.Response {
	return web.Text("Posts/Create")
}

func Store(r *web.Request) *web.Response {
	return web.Text("Posts/Store")
}

func Show(r *web.Request) *web.Response {
	return web.Text("Posts/Show")
}

func Edit(r *web.Request) *web.Response {
	return web.Text("Posts/Edit")
}

func Update(r *web.Request) *web.Response {
	return web.Text("Posts/Update")
}

func Destroy(r *web.Request) *web.Response {
	return web.Text("Posts/Destroy")
}
