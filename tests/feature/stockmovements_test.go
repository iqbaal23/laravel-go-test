package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestStockMovementsAreListed(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	category := client.Create(factories.Category)
	product := client.Create(factories.Product.For("category", category), func(p *models.Product) {
		p.Name = "Keyboard Mekanik"
	})
	client.Create(factories.StockMovement.For("product", product), func(m *models.StockMovement) {
		m.Type = models.MovementIn
		m.Quantity = 10
	})

	client.ActingAs(&user).Get("/stock-movements").
		AssertOK().
		AssertInertia("StockMovements/Index").
		AssertProp("movements.total", 1).
		AssertProp("movements.data.0.type", "in").
		AssertProp("movements.data.0.quantity", 10).
		AssertProp("movements.data.0.product.name", "Keyboard Mekanik")
}

func TestStockInIncreasesProductStock(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	category := client.Create(factories.Category)
	product := client.Create(factories.Product.For("category", category), func(p *models.Product) {
		p.Stock = 5
	})

	client.ActingAs(&user).Post("/stock-movements", url.Values{
		"product_id": {fmt.Sprintf("%d", product.ID)},
		"type":       {"in"},
		"quantity":   {"3"},
		"note":       {"Pembelian supplier"},
	}).AssertRedirect("/stock-movements")

	client.AssertDatabaseHas("products", db.Values{"id": product.ID, "stock": 8})
	client.AssertDatabaseHas("stock_movements", db.Values{
		"product_id": product.ID,
		"type":       "in",
		"quantity":   3,
		"note":       "Pembelian supplier",
	})
}

func TestStockOutDecreasesProductStock(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	category := client.Create(factories.Category)
	product := client.Create(factories.Product.For("category", category), func(p *models.Product) {
		p.Stock = 10
	})

	client.ActingAs(&user).Post("/stock-movements", url.Values{
		"product_id": {fmt.Sprintf("%d", product.ID)},
		"type":       {"out"},
		"quantity":   {"4"},
	}).AssertRedirect("/stock-movements")

	client.AssertDatabaseHas("products", db.Values{"id": product.ID, "stock": 6})
	client.AssertDatabaseCount("stock_movements", 1)
}

func TestStockOutFailsWhenStockIsInsufficient(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	category := client.Create(factories.Category)
	product := client.Create(factories.Product.For("category", category), func(p *models.Product) {
		p.Stock = 5
	})

	client.ActingAs(&user).
		From("/stock-movements/create").
		Post("/stock-movements", url.Values{
			"product_id": {fmt.Sprintf("%d", product.ID)},
			"type":       {"out"},
			"quantity":   {"10"},
		}).
		AssertRedirectBackWithErrors("quantity")

	client.AssertDatabaseHas("products", db.Values{"id": product.ID, "stock": 5})
	client.AssertDatabaseCount("stock_movements", 0)
}

func TestStockMovementsRequireAValidType(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	category := client.Create(factories.Category)
	product := client.Create(factories.Product.For("category", category))

	client.ActingAs(&user).
		From("/stock-movements/create").
		Post("/stock-movements", url.Values{
			"product_id": {fmt.Sprintf("%d", product.ID)},
			"type":       {"hold"},
			"quantity":   {"1"},
		}).
		AssertRedirectBackWithErrors("type")
}
