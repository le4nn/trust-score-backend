package models

import "time"

// SubscriptionPlan represents an available plan
type SubscriptionPlan struct {
    ID          string  `json:"id"`
    Name        string  `json:"name"`
    Description string  `json:"description"`
    PriceUSD    float64 `json:"price_usd"`
    Interval    string  `json:"interval"` // monthly, yearly
    IsPremium   bool    `json:"is_premium"`
}

// AddCardRequest is a mock request for adding a card
// Note: Do NOT store full PAN/CVC in production. Here we mock tokenization.
type AddCardRequest struct {
    CardNumber string `json:"card_number" binding:"required"`
    ExpMonth   int    `json:"exp_month" binding:"required,min=1,max=12"`
    ExpYear    int    `json:"exp_year" binding:"required"`
    CVC        string `json:"cvc" binding:"required"`
}

type SubscribeRequest struct {
    PlanID string `json:"plan_id" binding:"required"`
}

type BillingInfo struct {
    HasCard   bool   `json:"has_card"`
    CardBrand string `json:"card_brand,omitempty"`
    Last4     string `json:"last4,omitempty"`
    Plan      string `json:"plan,omitempty"`
    IsPremium bool   `json:"is_premium"`
}

// MongoCard stores masked card info (mock)
type MongoCard struct {
    UserObjectID string    `bson:"user_id" json:"user_id"`
    Brand        string    `bson:"brand" json:"brand"`
    Last4        string    `bson:"last4" json:"last4"`
    AddedAt      time.Time `bson:"added_at" json:"added_at"`
}
