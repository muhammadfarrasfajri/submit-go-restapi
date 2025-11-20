package model

type Account struct {
	ID            int     `gorm:"primaryKey;autoIncrement" json:"id"`
	AccountNumber string  `gorm:"type:varchar(50);unique;not null" json:"account_number"`
	Balance       float64 `gorm:"type:decimal(15,2);default:0" json:"balance"`
}

type TransferRequest struct {
	SenderAccount   string  `json:"sender_account" binding:"required"`
	ReceiverAccount string  `json:"receiver_account" binding:"required"`
	Amount          float64 `json:"amount" binding:"required,gt=0"`
}