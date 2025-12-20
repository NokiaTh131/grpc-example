package model

type Order struct {
	ID         uint32  `gorm:"primarykey"`
	UserId     uint32  `gorm:"not null"`
	ItemName   string  `gorm:"not null"`
	TotalPrice float64 `gorm:"not null"`
	Quantity   uint32  `gorm:"not null"`
}
