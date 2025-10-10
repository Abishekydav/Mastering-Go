package db

import (
	"fmt"
	"log"
	"task/config"
	"task/model"

	"gorm.io/gorm"
)

func InitDB(cfg *config.Config) error {
	return config.InitDB(cfg)
}

func InitMigrate() error {
	db := config.GetDB()
	if db == nil {
		return fmt.Errorf("database not initialized")
	}

	if err := db.AutoMigrate(&model.User{}); err != nil {
		return fmt.Errorf("failed to migrate database: %w", err)
	}

	log.Println("Database migrated successfully")
	return nil
}

func GetDB() *gorm.DB {
	return config.GetDB()
}

func CreateUser(user *model.User) error {
	return GetDB().Create(user).Error
}

func GetUserByID(id uint) (*model.User, error) {
	var user model.User
	err := GetDB().First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func GetAllUsers() ([]model.User, error) {
	var users []model.User

	err := GetDB().Order("id DESC").Find(&users).Error
	if err != nil {
		return nil, err
	}

	return users, nil
}

func UpdateUser(user *model.User) error {
	return GetDB().Save(user).Error
}

func DeleteUser(id uint) error {
	return GetDB().Delete(&model.User{}, id).Error
}

func UserExists(email string) (bool, error) {
	var count int64
	err := GetDB().Model(&model.User{}).Where("email = ?", email).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}