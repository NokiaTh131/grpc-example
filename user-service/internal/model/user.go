package model

type User struct {
	ID    uint32 `gorm:"primarykey"`
	Name  string `gorm:"not null"`
	Email string `gorm:"unique;not null"`
}
