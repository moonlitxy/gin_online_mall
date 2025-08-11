package service

import (
	"errors"

	"gin_online_mall/internal/model"
	"gin_online_mall/pkg/database"
	gorm "gorm.io/gorm"
)

type UserProfileService struct{}

func (s *UserProfileService) GetUserProfile(userID uint) (*model.User, error) {
	var user model.User
	result := database.DB.First(&user, userID)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, result.Error
	}
	return &user, nil
}

func (s *UserProfileService) UpdateUserProfile(user *model.User) error {
	result := database.DB.Save(user)
	return result.Error
}

func (s *UserProfileService) ChangePassword(userID uint, oldPassword, newPassword string) error {
	var user model.User
	result := database.DB.First(&user, userID)
	if result.Error != nil {
		return result.Error
	}

	if !user.CheckPassword(oldPassword) {
		return errors.New("old password does not match")
	}

	user.SetPassword(newPassword)
	result = database.DB.Save(&user)
	return result.Error
}