package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"trust-score-backend/internal/database"
	"trust-score-backend/internal/models"
	"trust-score-backend/internal/utils"
)

var (
	ErrInvalidCard = errors.New("invalid card data")
	ErrPlanNotFound = errors.New("plan not found")
)

type BillingService struct {
	db         *mongo.Database
	jwtManager *utils.JWTManager
}

func NewBillingService(db *mongo.Database, jwt *utils.JWTManager) *BillingService {
	return &BillingService{db: db, jwtManager: jwt}
}

func (s *BillingService) ListPlans() []models.SubscriptionPlan {
	return []models.SubscriptionPlan{
		{ID: "free", Name: "Free", Description: "Бесплатный план с базовыми моделями", PriceUSD: 0, Interval: "monthly", IsPremium: false},
		{ID: "pro_monthly", Name: "Pro", Description: "Доступ к продвинутым моделям ИИ", PriceUSD: 9.99, Interval: "monthly", IsPremium: true},
		{ID: "pro_yearly", Name: "Pro Yearly", Description: "Годовая подписка со скидкой", PriceUSD: 99.0, Interval: "yearly", IsPremium: true},
	}
}

// AddCard stores masked card info (mock tokenization)
func (s *BillingService) AddCard(ctx context.Context, userEmail, cardNumber string) error {
	trim := strings.ReplaceAll(cardNumber, " ", "")
	if len(trim) < 12 {
		return ErrInvalidCard
	}
	last4 := trim[len(trim)-4:]
	brand := detectBrand(trim)

	cards := database.GetCollection(s.db, database.CardsCollection)
	_, err := cards.UpdateOne(ctx,
		bson.M{"user_id": userEmail},
		bson.M{"$set": bson.M{
			"brand":    brand,
			"last4":    last4,
			"added_at": time.Now(),
		}},
		options.Update().SetUpsert(true),
	)
	return err
}

// Subscribe updates user's plan and premium flag and returns a fresh access token
func (s *BillingService) Subscribe(ctx context.Context, userEmail string, planID string) (string, error) {
	plan, ok := s.getPlan(planID)
	if !ok {
		return "", ErrPlanNotFound
	}
	usersCol := database.GetCollection(s.db, database.UsersCollection)
	_, err := usersCol.UpdateOne(ctx,
		bson.M{"email": userEmail},
		bson.M{"$set": bson.M{
			"is_premium": plan.IsPremium,
			"plan":       plan.ID,
			"updated_at": time.Now(),
		}},
	)
	if err != nil {
		return "", err
	}
	// load user for token data
	mUser, err := s.getUserByEmail(ctx, userEmail)
	if err != nil {
		return "", err
	}
	// issue new access token reflecting premium
	temp := &models.User{ID: 1, Email: mUser.Email, Name: mUser.Name, IsActive: mUser.IsActive, IsPremium: plan.IsPremium}
	access, _, err := s.jwtManager.GenerateAccessToken(temp)
	return access, err
}

// Unsubscribe resets user premium and plan and returns fresh non-premium access token
func (s *BillingService) Unsubscribe(ctx context.Context, userEmail string) (string, error) {
	usersCol := database.GetCollection(s.db, database.UsersCollection)
	_, err := usersCol.UpdateOne(ctx,
		bson.M{"email": userEmail},
		bson.M{"$set": bson.M{
			"is_premium": false,
			"plan":       "free",
			"updated_at": time.Now(),
		}},
	)
	if err != nil {
		return "", err
	}
	mUser, err := s.getUserByEmail(ctx, userEmail)
	if err != nil {
		return "", err
	}
	temp := &models.User{ID: 1, Email: mUser.Email, Name: mUser.Name, IsActive: mUser.IsActive, IsPremium: false}
	access, _, err := s.jwtManager.GenerateAccessToken(temp)
	return access, err
}

func (s *BillingService) GetBillingInfo(ctx context.Context, userEmail string) (*models.BillingInfo, error) {
	users := database.GetCollection(s.db, database.UsersCollection)
	cards := database.GetCollection(s.db, database.CardsCollection)
	var mu models.MongoUser
	if err := users.FindOne(ctx, bson.M{"email": userEmail}).Decode(&mu); err != nil {
		return nil, err
	}
	var card models.MongoCard
	hasCard := true
	if err := cards.FindOne(ctx, bson.M{"user_id": userEmail}).Decode(&card); err != nil {
		hasCard = false
	}
	return &models.BillingInfo{
		HasCard:   hasCard,
		CardBrand: card.Brand,
		Last4:     card.Last4,
		Plan:      mu.Plan,
		IsPremium: mu.IsPremium,
	}, nil
}

func (s *BillingService) getPlan(id string) (models.SubscriptionPlan, bool) {
	for _, p := range s.ListPlans() {
		if p.ID == id {
			return p, true
		}
	}
	return models.SubscriptionPlan{}, false
}

func (s *BillingService) getUserByEmail(ctx context.Context, email string) (*models.MongoUser, error) {
	users := database.GetCollection(s.db, database.UsersCollection)
	var mu models.MongoUser
	if err := users.FindOne(ctx, bson.M{"email": email}).Decode(&mu); err != nil {
		return nil, err
	}
	return &mu, nil
}

func detectBrand(num string) string {
	num = strings.TrimSpace(num)
	switch {
	case strings.HasPrefix(num, "4"):
		return "Visa"
	case strings.HasPrefix(num, "5"):
		return "Mastercard"
	case strings.HasPrefix(num, "3"):
		return "Amex"
	default:
		return "Card"
	}
}
