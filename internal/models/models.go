package models

type Student struct {
	Id    int    `gorm:"primaryKey" json:"id"`
	Name  string `gorm:"not null" json:"name" binding:"required"`
	Email string `gorm:"not null" json:"email" binding:"required,email"`
	Age   int    `gorm:"not null" json:"age" binding:"required,gte=1"`
}
