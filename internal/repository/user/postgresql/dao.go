package postgresql

import "github.com/MuhammedJavad/atm/internal/domain/user"

type userModel struct {
	ID           string `gorm:"column:id;type:uuid;primaryKey"`
	Email        string `gorm:"column:email;type:text"`
	PasswordHash string `gorm:"column:password_hash;type:text"`
}

func (userModel) TableName() string { return "users" }
func fromDomain(u user.User) userModel {
	return userModel{ID: u.ID, Email: u.Email, PasswordHash: u.PasswordHash}
}
func (m userModel) toDomain() user.User {
	return user.User{ID: m.ID, Email: m.Email, PasswordHash: m.PasswordHash}
}
