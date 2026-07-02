package repository

import (
    "todo-list-api/contract"
    "todo-list-api/database"

    "gorm.io/gorm"
)

type authRepository struct {
    db *gorm.DB
}

func NewAuthRepository(db *gorm.DB) contract.AuthRepository {
    return &authRepository{db: db}
}

func (r *authRepository) Register(username string, hashedPassword string) error {
    user := database.User{
        Username: username,
        Password: hashedPassword,
    }
    return r.db.Create(&user).Error
}

func (r *authRepository) FindUserByUsername(username string) (string, error) {
    var user database.User
    err := r.db.Where("username = ?", username).First(&user).Error
    if err != nil {
        return "", err
    }
    return user.Password, nil
}