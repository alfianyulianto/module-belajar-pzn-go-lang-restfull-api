package repository

import (
	"context"
	"database/sql"

	"golang-resufull-api/model/domain"
)

// INFO: biasakan ketika membuat parameter untuk function diawali dengan context

// INFO : saat menggunakan database ada baiknya function di repository mendukung database transactional
// INFO : sql.Tx artinya transactional (menggunakan begin -> menjadi object)
// INFO : sql.DB artinya sql biasa

// INFO : parameter ketiga kita butuh data aslinya

type CategoryRepository interface {
	Save(ctx context.Context, tx *sql.Tx, category domain.Category) domain.Category    //return category
	Update(ctx context.Context, tx *sql.Tx, category domain.Category) domain.Category  // return category
	Delete(ctx context.Context, tx *sql.Tx, category domain.Category)                  // tidak butuh return apa-apa
	FindById(ctx context.Context, tx *sql.Tx, categoryId int) (domain.Category, error) // return category
	FindAll(ctx context.Context, tx *sql.Tx) []domain.Category                         // return slice category
}
