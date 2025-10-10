package model

//import "time"

type User struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Email     string    `json:"email" gorm:"uniqueIndex;not null" binding:"required,email"`
	Users     string    `json:"user" gorm:"not null" binding:"required"`
	Message   string    `json:"message" gorm:"not null" binding:"required"`
	// CreatedAt time.Time `json:"-" gorm:"autoCreateTime"`
	// UpdatedAt time.Time `json:"-" gorm:"autoUpdateTime"`
}

func (User) TableName() string {
	return "users"
}

type UserCreate struct {
	Email   string `json:"email" binding:"required,email"`
	Users   string `json:"user" binding:"required"`
	Message string `json:"message" binding:"required"`
}

type UserUpdate struct {
	Users   *string `json:"user" binding:"omitempty,min=3,max=100"`
	Message *string `json:"message" binding:"omitempty,min=1,max=500"`
	Email   *string `json:"email" binding:"omitempty,email"`
}