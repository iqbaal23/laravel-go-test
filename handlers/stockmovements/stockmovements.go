package stockmovements

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	movements, err := model.Query[models.StockMovement]().
		With("product").
		OrderByDesc("created_at").
		OrderByDesc("id").
		Paginate(r, r.Page(15))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("StockMovements/Index", inertia.Props{
		"movements": movements.WithQueryString(),
	})
}

func Create(r *web.Request) *web.Response {
	products, err := model.Query[models.Product]().OrderBy("name").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("StockMovements/Create", inertia.Props{"products": products})
}

type StoreMovement struct {
	ProductID int64   `json:"product_id"`
	Type      string  `json:"type"`
	Quantity  int64   `json:"quantity"`
	Note      *string `json:"note"`
}

func (f *StoreMovement) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ProductID, rule.Required, model.Exists[models.Product]()),
		rule.Field(&f.Type, rule.Required, rule.In("in", "out")),
		rule.Field(&f.Quantity, rule.Required, rule.Min(1)),
		rule.Field(&f.Note, rule.Max(1000)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreMovement]()
	if err != nil {
		return web.Fail(err)
	}

	err = actions.RecordStockMovement(r, actions.StockMovementInput{
		ProductID: form.ProductID,
		Type:      models.MovementType(form.Type),
		Quantity:  form.Quantity,
		Note:      form.Note,
	})
	if errors.Is(err, actions.ErrInsufficientStock) {
		return web.Invalid("quantity", "Stok produk tidak mencukupi untuk pengeluaran.")
	}
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Pergerakan stok berhasil dicatat.")

	return web.RedirectRoute("stock-movements.index")
}
