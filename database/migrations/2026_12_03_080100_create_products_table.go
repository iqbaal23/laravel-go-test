package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createProductsTable(ctx context.Context) error {
	return schema.Create(ctx, "products", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("sku").Unique()
		table.ForeignID("category_id").Constrained()
		table.Decimal("price", 12, 2)
		table.Integer("stock").Default(0)
		table.Timestamps()

		table.Index("category_id")
	})
}
