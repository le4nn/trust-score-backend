package models

import (
	"time"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// User представляет пользователя в системе (для совместимости с JWT)
type User struct {
	ID       uint   `json:"id"`
	Email    string `json:"email"`
	Name     string `json:"name"`
	IsActive bool   `json:"is_active"`
	IsPremium bool  `json:"is_premium"`
}

// MongoUser представляет пользователя в MongoDB
type MongoUser struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Email     string            `bson:"email" json:"email"`
	Password  string            `bson:"password" json:"-"`
	Name      string            `bson:"name" json:"name"`
	IsActive  bool              `bson:"is_active" json:"is_active"`
	IsPremium bool              `bson:"is_premium" json:"is_premium"`
	Plan      string            `bson:"plan,omitempty" json:"plan,omitempty"`
	CreatedAt time.Time         `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time         `bson:"updated_at" json:"updated_at"`
}

// UserResponse представляет безопасный ответ с данными пользователя (без пароля)
type UserResponse struct {
	ID        uint      `json:"id"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	IsActive  bool      `json:"is_active"`
	IsPremium bool      `json:"is_premium"`
	CreatedAt time.Time `json:"created_at"`
}

// ToUserResponse конвертирует MongoUser в UserResponse
func (u *MongoUser) ToUserResponse() *UserResponse {
	return &UserResponse{
		ID:        uint(1), // Для совместимости с фронтендом
		Email:     u.Email,
		Name:      u.Name,
		IsActive:  u.IsActive,
		IsPremium: u.IsPremium,
		CreatedAt: u.CreatedAt,
	}
}

// FromRegisterRequest создает MongoUser из RegisterRequest
func NewMongoUserFromRegister(req *RegisterRequest, hashedPassword string) *MongoUser {
	now := time.Now()
	return &MongoUser{
		Email:     req.Email,
		Password:  hashedPassword,
		Name:      req.Name,
		IsActive:  true,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// MongoRefreshToken представляет refresh token в MongoDB
type MongoRefreshToken struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID    primitive.ObjectID `bson:"user_id" json:"user_id"`
	Token     string            `bson:"token" json:"token"`
	ExpiresAt time.Time         `bson:"expires_at" json:"expires_at"`
	IsRevoked bool              `bson:"is_revoked" json:"is_revoked"`
	CreatedAt time.Time         `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time         `bson:"updated_at" json:"updated_at"`
}

// NewMongoRefreshToken создает новый refresh token
func NewMongoRefreshToken(userID primitive.ObjectID, token string, expiresAt time.Time) *MongoRefreshToken {
	now := time.Now()
	return &MongoRefreshToken{
		UserID:    userID,
		Token:     token,
		ExpiresAt: expiresAt,
		IsRevoked: false,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// MongoPasswordResetToken представляет токен для сброса пароля в MongoDB
type MongoPasswordResetToken struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID    primitive.ObjectID `bson:"user_id" json:"user_id"`
	Email     string             `bson:"email" json:"email"`
	Token     string             `bson:"token" json:"token"`
	ExpiresAt time.Time          `bson:"expires_at" json:"expires_at"`
	IsUsed    bool               `bson:"is_used" json:"is_used"`
	CreatedAt time.Time          `bson:"created_at" json:"created_at"`
}

// NewMongoPasswordResetToken создает новый токен сброса пароля
func NewMongoPasswordResetToken(userID primitive.ObjectID, email, token string, expiresAt time.Time) *MongoPasswordResetToken {
	return &MongoPasswordResetToken{
		UserID:    userID,
		Email:     email,
		Token:     token,
		ExpiresAt: expiresAt,
		IsUsed:    false,
		CreatedAt: time.Now(),
	}
}
