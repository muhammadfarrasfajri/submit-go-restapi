package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/muhammadfarrasfajri/go-restfull-gin/model"
)

func main() {
	r := gin.Default()

	model.ConnectDatabase()

	r.GET("/account/:account_number", findData)
	r.POST("/account", createData)
	r.POST("/transfers", transfer)

	r.Run()
}

// GET /account/:account_number
func findData(c *gin.Context) {
	accountNumber := c.Param("account_number")
	var account model.Account

	if err := model.DB.Where("account_number = ?", accountNumber).First(&account).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "account not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"account": account})
}

// POST /account
func createData(c *gin.Context) {
	var account model.Account

	if err := c.ShouldBindJSON(&account); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	if account.AccountNumber == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "account_number is required"})
		return
	}

	var existing model.Account
	if err := model.DB.Where("account_number = ?", account.AccountNumber).First(&existing).Error; err == nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "account_number already exists"})
		return
	}

	if err := model.DB.Create(&account).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "account created successfully",
		"account": account,
	})
}

// POST /transfers
func transfer(c *gin.Context) {
	var req model.TransferRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	tx := model.DB.Begin()
	if tx.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to start transaction"})
		return
	}

	var sender, receiver model.Account

	if err := tx.Where("account_number = ?", req.SenderAccount).First(&sender).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusBadRequest, gin.H{"message": "sender account not found"})
		return
	}

	if sender.Balance < req.Amount {
		tx.Rollback()
		c.JSON(http.StatusBadRequest, gin.H{"message": "insufficient balance"})
		return
	}

	if err := tx.Where("account_number = ?", req.ReceiverAccount).First(&receiver).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusBadRequest, gin.H{"message": "receiver account not found"})
		return
	}

	// Kurangi saldo
	if err := tx.Model(&sender).Update("balance", sender.Balance-req.Amount).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to update sender balance"})
		return
	}

	// Tambah saldo
	if err := tx.Model(&receiver).Update("balance", receiver.Balance+req.Amount).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to update receiver balance"})
		return
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to commit transaction"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "transfer successful",
		"sender":   sender.AccountNumber,
		"receiver": receiver.AccountNumber,
		"amount":   req.Amount,
	})
}
