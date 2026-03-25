package repository

import (
	"errors"

	"gorm.io/gorm"
)

// BaseRepository for CRUD
type BaseRepository[T any] struct {
	db *gorm.DB
}

func (r *BaseRepository[T]) GetDB() *gorm.DB {
	return r.db
}

func NewBaseRepository[T any](db *gorm.DB) *BaseRepository[T] {
	return &BaseRepository[T]{db: db}
}

func (r *BaseRepository[T]) Create(entity *T) error {
	return r.db.Create(entity).Error
}

func (r *BaseRepository[T]) GetAll() ([]T, error) {
	var entities []T
	err := r.db.Find(&entities).Error
	if err != nil {
		return nil, err
	}
	return entities, nil
}

func (r *BaseRepository[T]) GetWithScopes(page, pageSize int, scopes ...func(*gorm.DB) *gorm.DB) ([]T, int64, error) {
	var entities []T
	var total int64

	// Query để đếm (chưa có paginate)
	query := r.db.Model(new(T)).Scopes(scopes...)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Query để lấy dữ liệu (thêm paginate vào cuối)
	err := query.Scopes(r.Paginate(page, pageSize)).Find(&entities).Error

	return entities, total, err
}

func (r *BaseRepository[T]) GetByID(id uint) (*T, error) {
	var entity T
	err := r.db.First(&entity, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil // Service found none
		}
		return nil, err // System error
	}
	return &entity, err
}

func (r *BaseRepository[T]) Delete(id uint) error {
	var entity T
	return r.db.Delete(&entity, id).Error
}

func (r *BaseRepository[T]) Update(entity *T) error {
	return r.db.Save(entity).Error
}

func (r *BaseRepository[T]) NewWithDB(tx *gorm.DB) *BaseRepository[T] {
	return &BaseRepository[T]{db: tx}
}

func (r *BaseRepository[T]) WithTransaction(fn func(tx *gorm.DB) error) error {
	return r.db.Transaction(fn)
}

// helper scope
func (r *BaseRepository[T]) Paginate(page, pageSize int) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		// Nếu truyền page = -1 hoặc pageSize = -1 thì không phân trang
		if page <= 0 && pageSize <= 0 {
			return db
		}

		if page <= 0 {
			page = 1
		}
		if pageSize <= 0 {
			pageSize = 10
		}

		offset := (page - 1) * pageSize
		return db.Offset(offset).Limit(pageSize)
	}
}
