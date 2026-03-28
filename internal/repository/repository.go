package repository

import (
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type Repository[T any] struct {
	Log *logrus.Logger
}

func (r *Repository[T]) Create(db *gorm.DB, entity *T) error {
	return db.Create(entity).Error
}

func (r *Repository[T]) Update(db *gorm.DB, entity *T) error {
	return db.Save(entity).Error
}

func (r *Repository[T]) Delete(db *gorm.DB, entity *T) error {
	return db.Delete(entity).Error
}

func (r *Repository[T]) FindById(db *gorm.DB, entity *T, id any) error {
	return db.Where("id = ?", id).First(entity).Error
}

func (r *Repository[T]) CountById(db *gorm.DB, id any) (int64, error) {
	var entity T
	var total int64
	err := db.Model(&entity).Where("id = ?", id).Count(&total).Error
	return total, err
}
