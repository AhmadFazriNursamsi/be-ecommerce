package main

import (
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"log"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

// ================= STRUCT ====================

type MidtransCallback struct {
	TransactionTime     string                 `json:"transaction_time"`
	TransactionStatus   string                 `json:"transaction_status"`
	TransactionID       string                 `json:"transaction_id"`
	StatusMessage       string                 `json:"status_message"`
	StatusCode          string                 `json:"status_code"`
	SignatureKey        string                 `json:"signature_key"`
	SettlementTime      string                 `json:"settlement_time"`
	PaymentType         string                 `json:"payment_type"`
	OrderID             string                 `json:"order_id"`
	MerchantID          string                 `json:"merchant_id"`
	GrossAmount         string                 `json:"gross_amount"`
	FraudStatus         string                 `json:"fraud_status"`
	Currency            string                 `json:"currency"`
	ExpiryTime          string                 `json:"expiry_time"`
	PaymentAmounts      []PaymentAmount        `json:"payment_amounts"`
	VANumbers           []VANumber             `json:"va_numbers"`
	Actions             []MidtransAction       `json:"actions"`
	CustomerDetails     CustomerDetail         `json:"customer_details"`
	Metadata            map[string]interface{} `json:"metadata"`
	PermataVaNumber     string                 `json:"permata_va_number"`
	BillKey             string                 `json:"bill_key"`
	BillerCode          string                 `json:"biller_code"`
	Store               string                 `json:"store"`
	MaskedCard          string                 `json:"masked_card"`
	Bank                string                 `json:"bank"`
	CardType            string                 `json:"card_type"`
	ApprovalCode        string                 `json:"approval_code"`
	ChannelResponseCode string                 `json:"channel_response_code"`
	ChannelResponseMsg  string                 `json:"channel_response_message"`
	ThreeDSVersion      string                 `json:"three_ds_version"`
}

type PaymentAmount struct {
	PaidAmount string `json:"paid_amount"`
}

type VANumber struct {
	Bank     string `json:"bank"`
	VANumber string `json:"va_number"`
}

type MidtransAction struct {
	Name   string `json:"name"`
	Method string `json:"method"`
	URL    string `json:"url"`
}

type CustomerDetail struct {
	Email     string `json:"email"`
	FullName  string `json:"full_name"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Phone     string `json:"phone"`
}

// ============ Helper SHA512 ================

func sha512hex(s string) string {
	sum := sha512.Sum512([]byte(s))
	return hex.EncodeToString(sum[:])
}

// ========== CALLBACK HANDLER FINAL ==========

func PaymentCallbackHandler(db *gorm.DB, config *Config) fiber.Handler {
	return func(c *fiber.Ctx) error {

		// 1️⃣ RAW BODY
		raw := string(c.Body())
		log.Println("📨 RAW CALLBACK BODY:", raw)

		// 2️⃣ Unmarshal
		var payload MidtransCallback
		if err := json.Unmarshal(c.Body(), &payload); err != nil {
			log.Println("❌ Error parse:", err)
			return c.SendStatus(200)
		}

		log.Println("📩 MIDTRANS CALLBACK PARSED:", payload)

		orderID := payload.OrderID
		status := payload.TransactionStatus
		statusCode := payload.StatusCode
		gross := payload.GrossAmount // WAJIB tetap "200000.00"
		signature := payload.SignatureKey
		serverKey := config.MidtransServerKey // WAJIB: SERVER KEY SANDBOX

		if orderID == "" {
			log.Println("⚠ Callback tanpa order_id, abaikan")
			return c.SendStatus(200)
		}

		// 3️⃣ VALIDATE SIGNATURE
		rawSig := orderID + statusCode + gross + serverKey
		expected := sha512hex(rawSig)

		if expected != signature {
			log.Println("❌ Signature tidak valid")
			log.Println("Expected:", expected)
			log.Println("Got     :", signature)
			return c.SendStatus(200) // tetap 200 agar Midtrans tidak ulang callback
		}

		log.Println("✅ Signature valid")

		// 4️⃣ Tentukan status pembayaran
		newStatus := OrderStatusPending
		switch status {
		case "capture", "settlement":
			newStatus = OrderStatusPaid
		case "cancel", "deny", "expire":
			newStatus = OrderStatusCancel
		case "pending":
			newStatus = OrderStatusPending
		}

		// 5️⃣ Update database order
		if err := db.Model(&Order{}).
			Where("order_code = ?", orderID).
			Update("status", newStatus).Error; err != nil {
			log.Println("❌ Gagal update DB:", err)
		}

		log.Println("✅ Order", orderID, "→ Updated to:", newStatus)

		// 6️⃣ Response ke Midtrans
		return c.JSON(fiber.Map{
			"message":   "OK",
			"order_id":  orderID,
			"newStatus": newStatus,
		})
	}
}
