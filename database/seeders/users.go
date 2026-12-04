package seeders

import (
	"context"

	"app/database/factories"
	"app/models"
)

func users(ctx context.Context) error {
	_, err := factories.User.Create(ctx, func(user *models.User) {
		user.Name = "Admin"
		user.Email = "admin@example.com"
	})

	return err
}
