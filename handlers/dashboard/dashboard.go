package dashboard

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

const lowStockThreshold = 10

func Show(r *web.Request) *web.Response {
	totalProducts, err := model.Query[models.Product]().Count(r)
	if err != nil {
		return web.Fail(err)
	}

	totalCategories, err := model.Query[models.Category]().Count(r)
	if err != nil {
		return web.Fail(err)
	}

	totalStock, err := model.Query[models.Product]().Sum[int64](r, "stock")
	if err != nil {
		return web.Fail(err)
	}

	lowStockCount, err := model.Query[models.Product]().WhereLt("stock", lowStockThreshold).Count(r)
	if err != nil {
		return web.Fail(err)
	}

	lowStock, err := model.Query[models.Product]().
		With("category").
		WhereLt("stock", lowStockThreshold).
		OrderBy("stock").
		OrderBy("id").
		Limit(10).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Dashboard", inertia.Props{
		"stats": map[string]int64{
			"totalProducts":   int64(totalProducts),
			"totalCategories": int64(totalCategories),
			"totalStock":      totalStock,
			"lowStockCount":   int64(lowStockCount),
		},
		"lowStock": lowStock,
	})
}
