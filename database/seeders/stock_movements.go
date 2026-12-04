package seeders

import (
	"context"
	"errors"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

var errNoCategories = errors.New("tidak ada kategori, jalankan seeder categories terlebih dahulu")

func stockMovements(ctx context.Context) error {
	products, err := model.Query[models.Product]().OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}

	for _, product := range products {
		for i := 0; i < 2; i++ {
			_, err := factories.StockMovement.For("product", product).Create(ctx)
			if err != nil {
				return err
			}
		}
	}

	return nil
}
