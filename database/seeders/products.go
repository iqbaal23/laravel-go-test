package seeders

import (
	"context"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

var productStocks = []int64{4, 8, 9, 25, 60, 120, 3, 150, 7, 45}

func products(ctx context.Context) error {
	categories, err := model.Query[models.Category]().OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}
	if len(categories) == 0 {
		return errNoCategories
	}

	for i := 0; i < 20; i++ {
		category := categories[i%len(categories)]

		_, err := factories.Product.For("category", category).Create(ctx, func(product *models.Product) {
			product.Stock = productStocks[i%len(productStocks)]
		})
		if err != nil {
			return err
		}
	}

	return nil
}
