package data

import "time"

type Payer struct {
	ID          int64     `json:"id"`
	PayerId     int64     `json:"payer_id"`
	GroupId     int64     `json:"group_id"`
	TotalAmount int32     `json:"total_amount"`
	PaidAt      time.Time `json:"paid_at"`
	CreatedAt   time.Time `json:"-"`
}

type Debtor struct {
	ID         int64     `json:"id"`
	DebtorId   int64     `json:"debtor_id"`
	GroupId    int64     `json:"group_id"`
	OwedAmount int32     `json:"owed_amount"`
	OwedAt     time.Time `json:"owed_at"`
	CreatedAt  time.Time `json:"-"`
}

type PaymentTransaction struct {
	ID         int64     `json:"id"`
	FromUserID int64     `json:"from_user_id"`
	ToUserID   int64     `json:"to_user_id"`
	PayAmount  int32     `json:"pay_amount"`
	PaidAt     time.Time `json:"paid_at"`
	CreatedAt  time.Time `json:"-"`
}

type Expense struct {
	ID          int64     `json:"id"`
	Description string    `json:"description"`
	GroupId     int64     `json:"group_id"`
	PaidBy      int64     `json:"paid_by"`
	TotalAmount int32     `json:"total_amount"`
	CreatedAt   time.Time `json:"-"`
}
