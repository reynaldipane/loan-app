package model

type User struct {
	UserID string `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	Name   string
	Email  string
	Loans  []Loan `gorm:"foreignKey:UserID"`
}

func (user *User) TableName() string {
	return "users"
}
