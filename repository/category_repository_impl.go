package repository

import (
	"context"
	"database/sql"
	"errors"

	"golang-resufull-api/helper"
	"golang-resufull-api/model/domain"
)

type CategoryRepositoryImpl struct {
}

func NewCategoryRepository() CategoryRepository {
	return &CategoryRepositoryImpl{}
}

func (repository *CategoryRepositoryImpl) Save(ctx context.Context, tx *sql.Tx, category domain.Category) domain.Category {
	SQL := `insert into category (name) values (?)`
	result, err := tx.ExecContext(ctx, SQL, category.Name)
	helper.PanicError(err)

	id, err := result.LastInsertId()
	helper.PanicError(err)

	// INFO: tambahkan id di category
	category.Id = int(id)
	return category
}

func (repository *CategoryRepositoryImpl) Update(ctx context.Context, tx *sql.Tx, category domain.Category) domain.Category {
	SQL := `update category set name = ? where id = ?`
	_, err := tx.ExecContext(ctx, SQL, category.Name, category.Id)
	helper.PanicError(err)

	// INFO: kita langsung return categornya karena tidak merubah id
	return category

}

func (repository *CategoryRepositoryImpl) Delete(ctx context.Context, tx *sql.Tx, category domain.Category) {
	SQL := `delete from category where id = ?`
	_, err := tx.ExecContext(ctx, SQL, category.Id)
	helper.PanicError(err)
}

func (repository *CategoryRepositoryImpl) FindById(ctx context.Context, tx *sql.Tx, categoryId int) (domain.Category, error) {
	SQL := `select id, name from category where id = ?`
	rows, err := tx.QueryContext(ctx, SQL, categoryId)
	helper.PanicError(err)
	defer rows.Close()

	category := domain.Category{}
	if rows.Next() {
		// INFO: rows.Scan() ambil data category, harus pointer
		err := rows.Scan(&category.Id, &category.Name)
		helper.PanicError(err)

		return category, nil
	} else {
		return category, errors.New("category not found")
	}

}

func (repository *CategoryRepositoryImpl) FindAll(ctx context.Context, tx *sql.Tx) []domain.Category {
	SQL := `select id, name from category`
	rows, err := tx.QueryContext(ctx, SQL)
	helper.PanicError(err)
	defer rows.Close()

	// INFO: buat slice untuk menampung data category
	var categories []domain.Category
	for rows.Next() {
		category := domain.Category{}
		err := rows.Scan(&category.Id, &category.Name)
		helper.PanicError(err)

		// INFO: append ke slice categories
		categories = append(categories, category)
	}

	return categories
}
