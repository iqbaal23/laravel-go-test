package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createStockMovementsTable(ctx context.Context) error {
	return schema.Create(ctx, "stock_movements", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("product_id").Constrained().CascadeOnDelete()
		table.Enum("type", "in", "out")
		table.Integer("quantity")
		table.Text("note").Nullable()
		table.Timestamps()

		table.Index("product_id")
		table.Index("created_at")
	})
}
