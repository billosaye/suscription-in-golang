package models

import "time"

type Subscription struct {
	ID            string    `json:"id" bson:"_id,omitempty"`
	UserName      string    `json:"user_name" bson:"user_name"`
	ServiceName   string    `json:"service_name" bson:"service_name"`
	Amount        float64   `json:"amount" bson:"amount"`
	BillingCycle  string    `json:"billing_cycle" bson:"billing_cycle"` // monthly, yearly, etc.
	NextBilling   time.Time `json:"next_billing" bson:"next_billing"`
	IsActive      bool      `json:"is_active" bson:"is_active"`
	CreatedAt     time.Time `json:"created_at" bson:"created_at"`
}
