package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var StockMovement = factory.New(func(fake *factory.Faker) models.StockMovement {
	return models.StockMovement{
		Type:     models.MovementType(fake.Pick("in", "out")),
		Quantity: int64(fake.Number(1, 100)),
	}
}).For("product", Product)
