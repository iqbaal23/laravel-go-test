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

func TestCategoriesAreListed(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.Create(factories.Category, func(c *models.Category) {
		c.Name = "Elektronik"
	})

	client.ActingAs(&user).Get("/categories").
		AssertOK().
		AssertInertia("Categories/Index").
		AssertProp("categories.0.name", "Elektronik")
}

func TestUsersCanCreateACategory(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Post("/categories", url.Values{"name": {"Furniture"}}).
		AssertRedirect("/categories").
		AssertFlash("toast", "Kategori berhasil ditambahkan.").
		AssertOK()

	client.AssertDatabaseHas("categories", db.Values{"name": "Furniture"})
}

func TestCategoryNamesMustBeUnique(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.Create(factories.Category, func(c *models.Category) {
		c.Name = "Elektronik"
	})

	client.ActingAs(&user).
		From("/categories/create").
		Post("/categories", url.Values{"name": {"Elektronik"}}).
		AssertRedirectBackWithErrors("name")
}

func TestUsersCanUpdateACategory(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	category := client.Create(factories.Category, func(c *models.Category) {
		c.Name = "Lama"
	})

	client.ActingAs(&user).
		Put(fmt.Sprintf("/categories/%d", category.ID), url.Values{"name": {"Baru"}}).
		AssertRedirect("/categories")

	client.AssertDatabaseHas("categories", db.Values{"id": category.ID, "name": "Baru"})
}

func TestUsersCanDeleteAnEmptyCategory(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	category := client.Create(factories.Category)

	client.ActingAs(&user).
		Delete(fmt.Sprintf("/categories/%d", category.ID)).
		AssertRedirect("/categories")

	client.AssertModelMissing(&category)
}

func TestCategoriesWithProductsCannotBeDeleted(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	category := client.Create(factories.Category)
	client.Create(factories.Product.For("category", category))

	client.ActingAs(&user).
		Delete(fmt.Sprintf("/categories/%d", category.ID)).
		AssertRedirect("/categories").
		AssertFlash("error", "Kategori masih memiliki produk dan tidak dapat dihapus.")

	client.AssertModelExists(&category)
}
