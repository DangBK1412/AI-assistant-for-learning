package repository

import "gorm.io/gorm"

// BaseRepository chứa các hàm CRUD dùng chung cho bất kỳ Model nào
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
    return &entity, err
}

func (r *BaseRepository[T]) Delete(id uint) error {
    var entity T
    return r.db.Delete(&entity, id).Error
}

func (r *BaseRepository[T]) Update(entity *T) error {
    return r.db.Save(entity).Error
}

// Transaction dùng chung cho mọi Repo
func (r *BaseRepository[T]) WithTransaction(fn func(tx *gorm.DB) error) error {
    return r.db.Transaction(fn)
}