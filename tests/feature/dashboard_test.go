package feature_test

import (
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheDashboardShowsInventoryStats(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	category := client.Create(factories.Category)
	client.Create(factories.Product.For("category", category), func(p *models.Product) {
		p.Name = "Produk Stok Rendah"
		p.Stock = 5
	})
	client.Create(factories.Product.For("category", category), func(p *models.Product) {
		p.Name = "Produk Stok Aman"
		p.Stock = 20
	})

	client.ActingAs(&user).Get("/dashboard").
		AssertOK().
		AssertInertia("Dashboard").
		AssertProp("stats.totalProducts", 2).
		AssertProp("stats.totalCategories", 1).
		AssertProp("stats.totalStock", 25).
		AssertProp("stats.lowStockCount", 1).
		AssertProp("lowStock.0.name", "Produk Stok Rendah")
}
