package repository

import (
	"context"

	"github.com/jmoiron/sqlx"
	"github.com/sanjoyksaha/go-expense-tracker-api/internal/model"
)

type CategoryRepository struct {
	db *sqlx.DB
}

func NewCategoryRepository(db *sqlx.DB) *CategoryRepository {
	return &CategoryRepository{db: db}
}

func (r *CategoryRepository) Create(ctx context.Context, category *model.Category) error {
	query := "INSERT INTO categories (user_id, name) VALUES (?, ?)"
	result, err := r.db.ExecContext(ctx, query, category.UserID, category.Name)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	return r.db.GetContext(ctx, category, "SELECT * FROM categories WHERE id = ? and user_id = ?", id, category.UserID)
}
