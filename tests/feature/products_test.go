package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func productForm(categoryID int64) url.Values {
	return url.Values{
		"name":        {"Kertas A4"},
		"sku":         {"SKU-TEST-001"},
		"category_id": {fmt.Sprintf("%d", categoryID)},
		"price":       {"15000.50"},
		"stock":       {"12"},
	}
}

func TestProductsAreListed(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	category := client.Create(factories.Category)
	client.Create(factories.Product.For("category", category), func(p *models.Product) {
		p.Name = "Keyboard Mekanik"
		p.SKU = "SKU-KB-001"
	})

	client.ActingAs(&user).Get("/products").
		AssertOK().
		AssertInertia("Products/Index").
		AssertProp("products.total", 1).
		AssertProp("products.data.0.name", "Keyboard Mekanik").
		AssertProp("products.data.0.category.name", category.Name)
}

func TestUsersCanCreateAProduct(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	category := client.Create(factories.Category)

	client.ActingAs(&user).Post("/products", productForm(category.ID)).
		AssertRedirect("/products").
		AssertFlash("toast", "Produk berhasil ditambahkan.")

	client.AssertDatabaseHas("products", db.Values{
		"name":        "Kertas A4",
		"sku":         "SKU-TEST-001",
		"category_id": category.ID,
		"stock":       12,
	})
}

func TestProductSKUMustBeUnique(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	category := client.Create(factories.Category)
	client.Create(factories.Product.For("category", category), func(p *models.Product) {
		p.SKU = "SKU-TEST-001"
	})

	client.ActingAs(&user).
		From("/products/create").
		Post("/products", productForm(category.ID)).
		AssertRedirectBackWithErrors("sku")
}

func TestProductsRequireEveryField(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).
		From("/products/create").
		Post("/products", url.Values{}).
		AssertRedirectBackWithErrors("name", "sku", "category_id", "price", "stock")
}

func TestProductsCanBeSearched(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	category := client.Create(factories.Category)
	client.Create(factories.Product.For("category", category), func(p *models.Product) {
		p.Name = "Keyboard Mekanik"
		p.SKU = "SKU-KB-001"
	})
	client.Create(factories.Product.For("category", category), func(p *models.Product) {
		p.Name = "Mouse Wireless"
		p.SKU = "SKU-MS-002"
	})

	client.ActingAs(&user).Get("/products?search=keyb").
		AssertOK().
		AssertInertia("Products/Index").
		AssertProp("search", "keyb").
		AssertProp("products.total", 1).
		AssertProp("products.data.0.name", "Keyboard Mekanik")

	client.ActingAs(&user).Get("/products?search=SKU-MS").
		AssertOK().
		AssertProp("products.total", 1).
		AssertProp("products.data.0.sku", "SKU-MS-002")
}

func TestProductsArePaginated(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	category := client.Create(factories.Category)

	for i := 0; i < 16; i++ {
		client.Create(factories.Product.For("category", category), func(p *models.Product) {
			p.SKU = fmt.Sprintf("SKU-PAGE-%02d", i)
		})
	}

	client.ActingAs(&user).Get("/products").
		AssertOK().
		AssertInertia("Products/Index").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Scope("products", func(products *webtest.JSON) {
				products.
					Equals("total", 16).
					Equals("last_page", 2).
					Equals("current_page", 1).
					Count("data", 15).
					Etc()
			})
		})

	client.ActingAs(&user).Get("/products?page=2").
		AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Scope("products", func(products *webtest.JSON) {
				products.Equals("current_page", 2).Count("data", 1).Etc()
			})
		})
}

func TestUsersCanUpdateAProduct(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	category := client.Create(factories.Category)
	product := client.Create(factories.Product.For("category", category))

	form := productForm(category.ID)
	form.Set("name", "Produk Baru")
	form.Set("sku", "SKU-UPDATED")
	form.Set("stock", "30")

	client.ActingAs(&user).
		Put(fmt.Sprintf("/products/%d", product.ID), form).
		AssertRedirect("/products")

	client.AssertDatabaseHas("products", db.Values{
		"id":    product.ID,
		"name":  "Produk Baru",
		"sku":   "SKU-UPDATED",
		"stock": 30,
	})
}

func TestUsersCanDeleteAProduct(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	category := client.Create(factories.Category)
	product := client.Create(factories.Product.For("category", category))

	client.ActingAs(&user).
		Delete(fmt.Sprintf("/products/%d", product.ID)).
		AssertRedirect("/products")

	client.AssertModelMissing(&product)
}
