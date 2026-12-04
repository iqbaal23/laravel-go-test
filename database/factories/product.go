package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Product = factory.New(func(fake *factory.Faker) models.Product {
	return models.Product{
		Name:  fake.Words(3),
		SKU:   "SKU-" + fake.Unique().Alphanumeric(8),
		Price: fake.Decimal(1000, 1000000, 2),
		Stock: int64(fake.Number(0, 500)),
	}
}).For("category", Category)
