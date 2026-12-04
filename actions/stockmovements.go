package actions

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var ErrInsufficientStock = errors.New("stok produk tidak mencukupi")

type StockMovementInput struct {
	ProductID int64
	Type      models.MovementType
	Quantity  int64
	Note      *string
}

func RecordStockMovement(ctx context.Context, input StockMovementInput) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		product, err := model.Query[models.Product]().
			WhereEq("id", input.ProductID).
			LockForUpdate().
			First(ctx)
		if err != nil {
			return err
		}

		var newStock int64

		switch input.Type {
		case models.MovementIn:
			newStock = product.Stock + input.Quantity
		case models.MovementOut:
			if product.Stock < input.Quantity {
				return ErrInsufficientStock
			}
			newStock = product.Stock - input.Quantity
		default:
			return fmt.Errorf("jenis pergerakan tidak dikenal: %q", input.Type)
		}

		if err := model.Update(ctx, &product, db.Values{"stock": newStock}); err != nil {
			return err
		}

		movement := models.StockMovement{
			ProductID: input.ProductID,
			Type:      input.Type,
			Quantity:  input.Quantity,
			Note:      input.Note,
		}

		return model.Create(ctx, &movement)
	})
}
