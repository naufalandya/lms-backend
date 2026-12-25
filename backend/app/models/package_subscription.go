package model

import (
	"database/sql"
	"time"
)

// =============================================================================
// PACKAGE & SUBSCRIPTION — DB MODELS
// =============================================================================

// ─── Package ─────────────────────────────────────────────────────────────────

type Package struct {
	ID           string        `db:"id"            json:"id"`
	Name         string        `db:"name"          json:"name"`
	Description  *string       `db:"description"   json:"description"`
	PriceMonthly int64         `db:"price_monthly" json:"price_monthly"`
	PriceYearly  int64         `db:"price_yearly"  json:"price_yearly"`
	Currency     string        `db:"currency"      json:"currency"`
	Features     []string      `db:"-"             json:"features"` // scanned from JSONB
	Limits       PackageLimits `db:"-"             json:"limits"`   // scanned from JSONB
	IsActive     bool          `db:"is_active"     json:"is_active"`
	IsPopular    bool          `db:"is_popular"    json:"is_popular"`
	IsFree       bool          `db:"is_free"       json:"is_free"`
	SortOrder    int           `db:"sort_order"    json:"sort_order"`
	TrialDays    int           `db:"trial_days"    json:"trial_days"`
	CreatedAt    time.Time     `db:"created_at"    json:"created_at"`
	UpdatedAt    time.Time     `db:"updated_at"    json:"updated_at"`
}

type PackageWithRaw struct {
	Package
	FeaturesRaw []byte `db:"features"`
	LimitsRaw   []byte `db:"limits"`
}

// ─── Coupon ──────────────────────────────────────────────────────────────────

type Coupon struct {
	ID                 string     `db:"id"                   json:"id"`
	Code               string     `db:"code"                 json:"code"`
	Type               CouponType `db:"type"                 json:"type"`
	Value              float64    `db:"value"                json:"value"`
	MaxUses            *int       `db:"max_uses"             json:"max_uses"`
	UsesCount          int        `db:"uses_count"           json:"uses_count"`
	MaxUsesPerUser     int        `db:"max_uses_per_user"    json:"max_uses_per_user"`
	ValidFrom          time.Time  `db:"valid_from"           json:"valid_from"`
	ValidUntil         *time.Time `db:"valid_until"          json:"valid_until"`
	ApplicablePackages []string   `db:"applicable_packages"  json:"applicable_packages"`
	MinPurchaseAmount  int64      `db:"min_purchase_amount"  json:"min_purchase_amount"`
	IsActive           bool       `db:"is_active"            json:"is_active"`
	Description        *string    `db:"description"          json:"description"`
	CreatedBy          string     `db:"created_by"           json:"created_by"`
	CreatedAt          time.Time  `db:"created_at"           json:"created_at"`
	UpdatedAt          time.Time  `db:"updated_at"           json:"updated_at"`
}

// ─── Coupon Usage ─────────────────────────────────────────────────────────────

type CouponUsage struct {
	ID             string    `db:"id"              json:"id"`
	CouponID       string    `db:"coupon_id"       json:"coupon_id"`
	UserID         string    `db:"user_id"         json:"user_id"`
	SubscriptionID *string   `db:"subscription_id" json:"subscription_id"`
	DiscountAmount int64     `db:"discount_amount" json:"discount_amount"`
	UsedAt         time.Time `db:"used_at"         json:"used_at"`
}

// ─── Subscription ─────────────────────────────────────────────────────────────

type Subscription struct {
	ID                 string             `db:"id"                   json:"id"`
	UserID             string             `db:"user_id"              json:"user_id"`
	PackageID          string             `db:"package_id"           json:"package_id"`
	Status             SubscriptionStatus `db:"status"               json:"status"`
	BillingCycle       BillingCycle       `db:"billing_cycle"        json:"billing_cycle"`
	Amount             int64              `db:"amount"               json:"amount"`
	Currency           string             `db:"currency"             json:"currency"`
	DiscountAmount     int64              `db:"discount_amount"      json:"discount_amount"`
	FinalAmount        int64              `db:"final_amount"         json:"final_amount"`
	AutoRenew          bool               `db:"auto_renew"           json:"auto_renew"`
	TrialEndsAt        *time.Time         `db:"trial_ends_at"        json:"trial_ends_at"`
	StartedAt          *time.Time         `db:"started_at"           json:"started_at"`
	ExpiresAt          *time.Time         `db:"expires_at"           json:"expires_at"`
	NextBillingDate    *time.Time         `db:"next_billing_date"    json:"next_billing_date"`
	CancelledAt        *time.Time         `db:"cancelled_at"         json:"cancelled_at"`
	CancelReason       *string            `db:"cancel_reason"        json:"cancel_reason"`
	CancelReasonDetail *string            `db:"cancel_reason_detail" json:"cancel_reason_detail"`
	PaymentProvider    *string            `db:"payment_provider"     json:"payment_provider"`
	ExternalRef        *string            `db:"external_ref"         json:"external_ref"`
	CouponID           *string            `db:"coupon_id"            json:"coupon_id"`
	Metadata           sql.RawBytes       `db:"metadata"             json:"-"`
	CreatedAt          time.Time          `db:"created_at"           json:"created_at"`
	UpdatedAt          time.Time          `db:"updated_at"           json:"updated_at"`
}

// ─── Invoice ─────────────────────────────────────────────────────────────────

type Invoice struct {
	ID                string        `db:"id"                  json:"id"`
	SubscriptionID    string        `db:"subscription_id"     json:"subscription_id"`
	UserID            string        `db:"user_id"             json:"user_id"`
	InvoiceNumber     string        `db:"invoice_number"      json:"invoice_number"`
	Amount            int64         `db:"amount"              json:"amount"`
	DiscountAmount    int64         `db:"discount_amount"     json:"discount_amount"`
	TaxAmount         int64         `db:"tax_amount"          json:"tax_amount"`
	FinalAmount       int64         `db:"final_amount"        json:"final_amount"`
	Currency          string        `db:"currency"            json:"currency"`
	Status            PaymentStatus `db:"status"              json:"status"`
	PaymentProvider   *string       `db:"payment_provider"    json:"payment_provider"`
	PaymentMethod     *string       `db:"payment_method"      json:"payment_method"`
	ExternalInvoiceID *string       `db:"external_invoice_id" json:"external_invoice_id"`
	ExternalPaymentID *string       `db:"external_payment_id" json:"external_payment_id"`
	PaymentURL        *string       `db:"payment_url"         json:"payment_url"`
	PDFURL            *string       `db:"pdf_url"             json:"pdf_url"`
	PaidAt            *time.Time    `db:"paid_at"             json:"paid_at"`
	RefundedAt        *time.Time    `db:"refunded_at"         json:"refunded_at"`
	RefundAmount      int64         `db:"refund_amount"       json:"refund_amount"`
	RefundReason      *string       `db:"refund_reason"       json:"refund_reason"`
	Metadata          sql.RawBytes  `db:"metadata"            json:"-"`
	DueDate           *time.Time    `db:"due_date"            json:"due_date"`
	CreatedAt         time.Time     `db:"created_at"          json:"created_at"`
	UpdatedAt         time.Time     `db:"updated_at"          json:"updated_at"`
}
