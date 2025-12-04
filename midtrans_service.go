package main

import (
	midtrans "github.com/midtrans/midtrans-go"
	"github.com/midtrans/midtrans-go/snap"
)

type MidtransService struct {
	ServerKey string
}

func NewMidtransService(serverKey string) *MidtransService {
	return &MidtransService{
		ServerKey: serverKey,
	}
}

func (m *MidtransService) CreateSnapTransaction(orderCode string, amount int64, customerName string, customerEmail string) (string, string, error) {
	midtrans.ServerKey = m.ServerKey
	midtrans.Environment = midtrans.Sandbox // ganti ke Production saat live

	req := &snap.Request{
		TransactionDetails: midtrans.TransactionDetails{
			OrderID:  orderCode,
			GrossAmt: amount,
		},
		CustomerDetail: &midtrans.CustomerDetails{
			FName: customerName,
			Email: customerEmail,
		},
	}

	snapResp, err := snap.CreateTransaction(req)
	if err != nil {
		return "", "", err
	}

	return snapResp.RedirectURL, snapResp.Token, nil
}
