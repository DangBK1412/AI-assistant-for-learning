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