package seeders

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var categoryNames = []string{
	"Elektronik",
	"Furniture",
	"Pakaian",
	"Makanan",
	"Alat Tulis",
}

func categories(ctx context.Context) error {
	for _, name := range categoryNames {
		if _, _, err := model.FirstOrCreate[models.Category](ctx,
			db.Values{"name": name},
			db.Values{"name": name},
		); err != nil {
			return err
		}
	}

	return nil
}
