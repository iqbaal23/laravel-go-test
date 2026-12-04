package categories

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	categories, err := model.Query[models.Category]().OrderBy("name").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Categories/Index", inertia.Props{"categories": categories})
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Categories/Create")
}

type StoreCategory struct {
	Name string `json:"name"`
}

func (f *StoreCategory) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255), model.Unique[models.Category]()),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreCategory]()
	if err != nil {
		return web.Fail(err)
	}

	category := models.Category{Name: form.Name}
	if err := model.Create(r, &category); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Kategori berhasil ditambahkan.")

	return web.RedirectRoute("categories.index")
}

func Edit(r *web.Request) *web.Response {
	category, err := model.FromRoute[models.Category](r, "category")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Categories/Edit", inertia.Props{"category": category})
}

type UpdateCategory struct {
	Name     string `json:"name"`
	category models.Category
}

func (f *UpdateCategory) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name,
			rule.Required,
			rule.Max(255),
			model.Unique[models.Category]().Ignore(f.category),
		),
	)
}

func Update(r *web.Request) *web.Response {
	category, err := model.FromRoute[models.Category](r, "category")
	if err != nil {
		return web.Fail(err)
	}

	form := UpdateCategory{category: category}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &category, db.Values{"name": form.Name}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Kategori berhasil diperbarui.")

	return web.RedirectRoute("categories.index")
}

func Destroy(r *web.Request) *web.Response {
	category, err := model.FromRoute[models.Category](r, "category")
	if err != nil {
		return web.Fail(err)
	}

	hasProducts, err := model.Query[models.Product]().WhereEq("category_id", category.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}

	if hasProducts {
		inertia.Flash(r, "error", "Kategori masih memiliki produk dan tidak dapat dihapus.")

		return web.RedirectRoute("categories.index")
	}

	if err := model.Delete(r, &category); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Kategori berhasil dihapus.")

	return web.RedirectRoute("categories.index")
}
