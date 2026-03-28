package test

import (
	"golang-clean/internal/entity"
)

func ClearUsers() {
	db.Where("1 = 1").Delete(&entity.User{})
}

func ClearAll() {
	ClearUsers()
}
