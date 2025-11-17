package usecase

import (
	"go-pos-api/models"
	"go-pos-api/repository"
	"go-pos-api/utils"
)

// RegisterUser menambahkan user baru dengan hash password
func RegisterUser(username, password, role string) (*models.User, error) {
	hash, err := utils.HashPassword(password)
	if err != nil {
		return nil, err
	}
	user := &models.User{Username: username, Password: hash, Role: role}
	err = repository.CreateUser(user)
	return user, err
}

// LoginUser memeriksa username & password lalu menghasilkan JWT token
func LoginUser(username, password string) (string, error) {
	user, err := repository.GetUserByUsername(username)
	if err != nil {
		return "", err
	}
	if !utils.CheckPasswordHash(password, user.Password) {
		return "", err
	}
	return utils.GenerateJWT(user.Username, user.Role)
}
