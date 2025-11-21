package service

import (
	"context"
	"errors"
	"log"
	"time"

	"golang.org/x/crypto/bcrypt"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"

	"trust-score-backend/internal/database"
	"trust-score-backend/internal/models"
	"trust-score-backend/internal/utils"
)

// Ошибки аутентификации
var (
	ErrUserAlreadyExists    = errors.New("пользователь с таким email уже существует")
	ErrInvalidCredentials   = errors.New("неверный email или пароль")
	ErrInvalidRefreshToken  = errors.New("недействительный refresh token")
	ErrUserNotFound         = errors.New("пользователь не найден")
)

type MongoAuthService struct {
	db           *mongo.Database
	jwtManager   *utils.JWTManager
	emailService *EmailService
}

func NewMongoAuthService(db *mongo.Database, jwtManager *utils.JWTManager, emailService *EmailService) *MongoAuthService {
	return &MongoAuthService{
		db:           db,
		jwtManager:   jwtManager,
		emailService: emailService,
	}
}

// Регистрация нового пользователя
func (s *MongoAuthService) Register(req *models.RegisterRequest) (*models.AuthResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	usersCollection := database.GetCollection(s.db, database.UsersCollection)

	// Проверяем, существует ли пользователь с таким email
	var existingUser models.MongoUser
	err := usersCollection.FindOne(ctx, bson.M{"email": req.Email}).Decode(&existingUser)
	if err == nil {
		return nil, ErrUserAlreadyExists
	}
	if !errors.Is(err, mongo.ErrNoDocuments) {
		return nil, err
	}

	// Хешируем пароль
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// Создаем нового пользователя
	user := models.NewMongoUserFromRegister(req, string(hashedPassword))

	result, err := usersCollection.InsertOne(ctx, user)
	if err != nil {
		return nil, err
	}

	user.ID = result.InsertedID.(primitive.ObjectID)

	// Генерируем токены
	return s.generateTokens(user)
}

// Авторизация пользователя
func (s *MongoAuthService) Login(req *models.LoginRequest) (*models.AuthResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	usersCollection := database.GetCollection(s.db, database.UsersCollection)

	var user models.MongoUser
	err := usersCollection.FindOne(ctx, bson.M{
		"email":     req.Email,
		"is_active": true,
	}).Decode(&user)
	
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}

	// Проверяем пароль
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, ErrInvalidCredentials
	}

	// Генерируем токены
	return s.generateTokens(&user)
}

// Обновление токенов по refresh token
func (s *MongoAuthService) RefreshTokens(req *models.RefreshTokenRequest) (*models.TokenResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Валидируем refresh token
	claims, err := s.jwtManager.ValidateToken(req.RefreshToken)
	if err != nil {
		return nil, ErrInvalidRefreshToken
	}

	if claims.Type != "refresh" {
		return nil, ErrInvalidRefreshToken
	}

	tokensCollection := database.GetCollection(s.db, database.RefreshTokensCollection)

	// Проверяем, что токен не отозван
	var refreshToken models.MongoRefreshToken
	err = tokensCollection.FindOne(ctx, bson.M{
		"token":      req.RefreshToken,
		"is_revoked": false,
	}).Decode(&refreshToken)
	
	if err != nil {
		return nil, ErrInvalidRefreshToken
	}

	// Проверяем срок действия
	if refreshToken.ExpiresAt.Before(time.Now()) {
		return nil, ErrInvalidRefreshToken
	}

	// Получаем пользователя
	usersCollection := database.GetCollection(s.db, database.UsersCollection)
	var user models.MongoUser
	err = usersCollection.FindOne(ctx, bson.M{
		"_id":       refreshToken.UserID,
		"is_active": true,
	}).Decode(&user)
	
	if err != nil {
		return nil, ErrUserNotFound
	}

	// Отзываем старый refresh token
	_, err = tokensCollection.UpdateOne(ctx, 
		bson.M{"_id": refreshToken.ID},
		bson.M{"$set": bson.M{
			"is_revoked": true,
			"updated_at": time.Now(),
		}},
	)
	if err != nil {
		return nil, err
	}

	// Генерируем новые токены
	authResponse, err := s.generateTokens(&user)
	if err != nil {
		return nil, err
	}

	return &models.TokenResponse{
		AccessToken:  authResponse.AccessToken,
		RefreshToken: authResponse.RefreshToken,
		ExpiresAt:    authResponse.ExpiresAt,
	}, nil
}

// Выход (отзыв refresh token)
func (s *MongoAuthService) Logout(refreshToken string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	tokensCollection := database.GetCollection(s.db, database.RefreshTokensCollection)

	_, err := tokensCollection.UpdateOne(ctx,
		bson.M{"token": refreshToken},
		bson.M{"$set": bson.M{
			"is_revoked": true,
			"updated_at": time.Now(),
		}},
	)
	return err
}

// Получение пользователя по ID
func (s *MongoAuthService) GetUserByID(userID uint) (*models.UserResponse, error) {
	// Для совместимости с существующим API, нужно будет адаптировать
	// В реальном проекте лучше использовать ObjectID напрямую
	return nil, errors.New("not implemented for MongoDB version")
}

// Генерация токенов и сохранение refresh token в БД
func (s *MongoAuthService) generateTokens(user *models.MongoUser) (*models.AuthResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Создаем временный User для совместимости с JWT
	tempUser := &models.User{
		ID:       1, // Временный ID для совместимости
		Email:    user.Email,
		Name:     user.Name,
		IsActive: user.IsActive,
		IsPremium: user.IsPremium,
	}

	// Генерируем access token
	accessToken, expiresAt, err := s.jwtManager.GenerateAccessToken(tempUser)
	if err != nil {
		return nil, err
	}

	// Генерируем refresh token
	refreshTokenString, refreshExpiresAt, err := s.jwtManager.GenerateRefreshToken(tempUser)
	if err != nil {
		return nil, err
	}

	// Сохраняем refresh token в БД
	refreshToken := models.NewMongoRefreshToken(user.ID, refreshTokenString, refreshExpiresAt)

	tokensCollection := database.GetCollection(s.db, database.RefreshTokensCollection)
	_, err = tokensCollection.InsertOne(ctx, refreshToken)
	if err != nil {
		return nil, err
	}

	return &models.AuthResponse{
		User:         user.ToUserResponse(),
		AccessToken:  accessToken,
		RefreshToken: refreshTokenString,
		ExpiresAt:    expiresAt,
	}, nil
}

// Очистка истекших refresh токенов (автоматически через TTL индекс)
func (s *MongoAuthService) CleanupExpiredTokens() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	tokensCollection := database.GetCollection(s.db, database.RefreshTokensCollection)

	// Удаляем отозванные токены (истекшие удаляются автоматически через TTL)
	_, err := tokensCollection.DeleteMany(ctx, bson.M{"is_revoked": true})
	return err
}

// ForgotPassword создает токен для сброса пароля
func (s *MongoAuthService) ForgotPassword(email string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	usersCollection := database.GetCollection(s.db, database.UsersCollection)

	// Проверяем существование пользователя
	var user models.MongoUser
	err := usersCollection.FindOne(ctx, bson.M{"email": email}).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			// Не раскрываем информацию о существовании email
			return "", nil
		}
		return "", err
	}

	// Генерируем токен сброса (случайная строка)
	resetToken := utils.GenerateRandomToken(32)
	expiresAt := time.Now().Add(1 * time.Hour) // Токен действителен 1 час

	// Сохраняем токен в БД
	resetTokensCollection := database.GetCollection(s.db, "password_reset_tokens")
	passwordResetToken := models.NewMongoPasswordResetToken(user.ID, email, resetToken, expiresAt)

	_, err = resetTokensCollection.InsertOne(ctx, passwordResetToken)
	if err != nil {
		return "", err
	}

	// Отправляем email с ссылкой для сброса
	if s.emailService != nil {
		err = s.emailService.SendPasswordResetEmail(email, resetToken)
		if err != nil {
			// Логируем ошибку, но не прерываем процесс
			log.Printf("Failed to send password reset email: %v", err)
		}
	}

	// В продакшене не возвращаем токен!
	// Для тестирования возвращаем
	return resetToken, nil
}

// ResetPassword сбрасывает пароль используя токен
func (s *MongoAuthService) ResetPassword(token, newPassword string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	resetTokensCollection := database.GetCollection(s.db, "password_reset_tokens")

	// Находим токен
	var resetToken models.MongoPasswordResetToken
	err := resetTokensCollection.FindOne(ctx, bson.M{
		"token":   token,
		"is_used": false,
		"expires_at": bson.M{"$gt": time.Now()},
	}).Decode(&resetToken)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			return errors.New("invalid or expired reset token")
		}
		return err
	}

	// Хешируем новый пароль
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	// Обновляем пароль пользователя
	usersCollection := database.GetCollection(s.db, database.UsersCollection)
	_, err = usersCollection.UpdateOne(
		ctx,
		bson.M{"_id": resetToken.UserID},
		bson.M{"$set": bson.M{
			"password":   string(hashedPassword),
			"updated_at": time.Now(),
		}},
	)
	if err != nil {
		return err
	}

	// Помечаем токен как использованный
	_, err = resetTokensCollection.UpdateOne(
		ctx,
		bson.M{"_id": resetToken.ID},
		bson.M{"$set": bson.M{"is_used": true}},
	)

	return err
}
