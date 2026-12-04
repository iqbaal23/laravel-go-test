package products

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type ProductFilters struct {
	Search string `json:"search"`
}

func Index(r *web.Request) *web.Response {
	filters := ProductFilters{}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	products, err := model.Query[models.Product]().
		With("category").
		When(filters.Search != "", func(q *model.Builder[models.Product]) *model.Builder[models.Product] {
			pattern := "%" + filters.Search + "%"

			return q.WhereGroup(func(q *model.Builder[models.Product]) *model.Builder[models.Product] {
				return q.WhereLike("name", pattern, false).OrWhereLike("sku", pattern, false)
			})
		}).
		OrderBy("name").
		OrderBy("id").
		Paginate(r, r.Page(15))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Products/Index", inertia.Props{
		"products": products.WithQueryString(),
		"search":   filters.Search,
	})
}

func Create(r *web.Request) *web.Response {
	categories, err := model.Query[models.Category]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Products/Create", inertia.Props{"categories": categories})
}

type StoreProduct struct {
	Name       string          `json:"name"`
	SKU        string          `json:"sku"`
	CategoryID int64           `json:"category_id"`
	Price      numeric.Decimal `json:"price"`
	Stock      int64           `json:"stock"`
}

func (f *StoreProduct) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.SKU, rule.Required, rule.Max(100), model.Unique[models.Product]("sku")),
		rule.Field(&f.CategoryID, rule.Required, model.Exists[models.Category]()),
		rule.Field(&f.Price, rule.Required, rule.Min(0)),
		rule.Field(&f.Stock, rule.Required, rule.Min(0)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreProduct]()
	if err != nil {
		return web.Fail(err)
	}

	product := models.Product{
		Name:       form.Name,
		SKU:        form.SKU,
		CategoryID: form.CategoryID,
		Price:      form.Price,
		Stock:      form.Stock,
	}
	if err := model.Create(r, &product); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Produk berhasil ditambahkan.")

	return web.RedirectRoute("products.index")
}

func Edit(r *web.Request) *web.Response {
	product, err := model.Query[models.Product]().With("category").FromRoute(r, "product")
	if err != nil {
		return web.Fail(err)
	}

	categories, err := model.Query[models.Category]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Products/Edit", inertia.Props{
		"product":    product,
		"categories": categories,
	})
}

type UpdateProduct struct {
	Name       string          `json:"name"`
	SKU        string          `json:"sku"`
	CategoryID int64           `json:"category_id"`
	Price      numeric.Decimal `json:"price"`
	Stock      int64           `json:"stock"`
	product    models.Product
}

func (f *UpdateProduct) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.SKU,
			rule.Required,
			rule.Max(100),
			model.Unique[models.Product]("sku").Ignore(f.product),
		),
		rule.Field(&f.CategoryID, rule.Required, model.Exists[models.Category]()),
		rule.Field(&f.Price, rule.Required, rule.Min(0)),
		rule.Field(&f.Stock, rule.Required, rule.Min(0)),
	)
}

func Update(r *web.Request) *web.Response {
	product, err := model.FromRoute[models.Product](r, "product")
	if err != nil {
		return web.Fail(err)
	}

	form := UpdateProduct{product: product}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &product, db.Values{
		"name":        form.Name,
		"sku":         form.SKU,
		"category_id": form.CategoryID,
		"price":       form.Price,
		"stock":       form.Stock,
	}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Produk berhasil diperbarui.")

	return web.RedirectRoute("products.index")
}

func Destroy(r *web.Request) *web.Response {
	product, err := model.FromRoute[models.Product](r, "product")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &product); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Produk berhasil dihapus.")

	return web.RedirectRoute("products.index")
}
