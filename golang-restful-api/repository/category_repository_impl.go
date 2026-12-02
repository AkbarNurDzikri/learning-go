package repository

import (
	"context"
	"database/sql"
	"golang-restful-api/exception"
	"golang-restful-api/helper"
	"golang-restful-api/model/domain"
)

type CategoryRepositoryImpl struct {}

func NewCategoryRepository() CategoryRepository {
	return &CategoryRepositoryImpl{}
}

func (repo *CategoryRepositoryImpl) Save(ctx context.Context, tx *sql.Tx, category domain.Category) domain.Category {
	query := `INSERT INTO category (name) VALUES($1) RETURNING id, name`
	
	err := tx.QueryRowContext(ctx, query, category.Name).Scan(&category.Id, &category.Name)
	
	helper.PanicIfError(err)

	return  category
}

func (repo *CategoryRepositoryImpl) Update(ctx context.Context, tx *sql.Tx, category domain.Category) domain.Category {
	query := `UPDATE category SET name = $1 WHERE id = $2`
	_, err := tx.ExecContext(ctx, query, category.Name, category.Id)
	if err != nil {
		panic(exception.NewNotFoundError(err.Error()))
	}

	return category
}

func (repo *CategoryRepositoryImpl) Delete(ctx context.Context, tx *sql.Tx, category domain.Category) {
	query := `DELETE FROM category WHERE id = $1`
	_, err := tx.ExecContext(ctx, query, category.Id)
	if err != nil {
		panic(exception.NewNotFoundError(err.Error()))
	}
}

func (repo *CategoryRepositoryImpl) FindById(ctx context.Context, tx *sql.Tx, categoryId int) (domain.Category, error) {
	query := `SELECT id, name FROM category WHERE id = $1`
	
	category := domain.Category{}

	err := tx.QueryRowContext(ctx, query, categoryId).Scan(&category.Id, &category.Name)

	if err != nil {
		panic(exception.NewNotFoundError(err.Error()))
	}

	return category, nil
}

func (repo *CategoryRepositoryImpl) FindAll(ctx context.Context, tx *sql.Tx) []domain.Category {
	query := `SELECT id, name FROM category`
	rows, err := tx.QueryContext(ctx, query)
	defer rows.Close()
	helper.PanicIfError(err)

	var categories []domain.Category

	for rows.Next() {
		category := domain.Category{}

		err := rows.Scan(&category.Id, &category.Name)
		helper.PanicIfError(err)

		categories = append(categories, category)
	}
	
	helper.PanicIfError(rows.Err())

	return categories
}