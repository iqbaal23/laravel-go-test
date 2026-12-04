package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/categories"
	"app/handlers/dashboard"
	"app/handlers/products"
	"app/handlers/sessions"
	"app/handlers/stockmovements"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Redirect("/", "/dashboard")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/dashboard", dashboard.Show).Name("dashboard")
		route.Post("/logout", sessions.Destroy).Name("logout")

		route.Resource("categories", routing.Resource{
			Index:   categories.Index,
			Create:  categories.Create,
			Store:   categories.Store,
			Edit:    categories.Edit,
			Update:  categories.Update,
			Destroy: categories.Destroy,
		})

		route.Resource("products", routing.Resource{
			Index:   products.Index,
			Create:  products.Create,
			Store:   products.Store,
			Edit:    products.Edit,
			Update:  products.Update,
			Destroy: products.Destroy,
		})

		route.Resource("stock-movements", routing.Resource{
			Index:  stockmovements.Index,
			Create: stockmovements.Create,
			Store:  stockmovements.Store,
		})
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
