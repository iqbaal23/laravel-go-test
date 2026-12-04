package seeders

import (
	laravel "go.laravel.com"
)

var All = []laravel.Seeder{
	{Name: "users", Run: users},
	{Name: "categories", Run: categories},
	{Name: "products", Run: products},
	{Name: "stock_movements", Run: stockMovements},
}
