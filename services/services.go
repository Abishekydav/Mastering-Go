package services

import (
	"errors"
	"fmt"
	"task/db"
	"task/model"

	"gorm.io/gorm"
)

func CreateUser(userCreate *model.UserCreate) (*model.User, error) {
	exists, err := db.UserExists(userCreate.Email)
	if err != nil {
		return nil, fmt.Errorf("failed to check user existence: %w", err)
	}
	if exists {
		return nil, errors.New("user with this email already exists")
	}

	user := &model.User{
		Email:   userCreate.Email,
		Users:   userCreate.Users,
		Message: userCreate.Message,
	}

	if err := db.CreateUser(user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return user, nil
}

func GetUserByID(id uint) (*model.User, error) {
	user, err := db.GetUserByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	return user, nil
}

func GetAllUsers() ([]model.User, error) {
	users, err := db.GetAllUsers()
	if err != nil {
		return nil, fmt.Errorf("failed to get users: %w", err)
	}

	return users, nil
}

func UpdateUser(id uint, userUpdate *model.UserUpdate) (*model.User, error) {
	user, err := db.GetUserByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	if userUpdate.Users != nil {
		user.Users = *userUpdate.Users
	}
	if userUpdate.Message != nil {
		user.Message = *userUpdate.Message
	}
	if userUpdate.Email != nil && *userUpdate.Email != user.Email {
		exists, err := db.UserExists(*userUpdate.Email)
		if err != nil {
			return nil, fmt.Errorf("failed to check email existence: %w", err)
		}
		if exists {
			return nil, errors.New("email already in use")
		}
		user.Email = *userUpdate.Email
	}

	if err := db.UpdateUser(user); err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	return user, nil
}

func DeleteUser(id uint) error {
	_, err := db.GetUserByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("user not found")
		}
		return fmt.Errorf("failed to get user: %w", err)
	}

	if err := db.DeleteUser(id); err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	return nil
}