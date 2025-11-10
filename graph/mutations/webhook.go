package mutations

import (
	"encoding/json"
	"net/http"
	"qrcode-backend/graph/model"
)

func WebhookHandler(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		CheckoutID string `json:"checkout_id"`
		Status     string `json:"status"`
	}
	json.NewDecoder(r.Body).Decode(&payload)

	// В реальной реализации обновляем статус в БД
	_ = model.Checkout{
		ID:     payload.CheckoutID,
		Status: payload.Status,
	}

	w.WriteHeader(http.StatusOK)
}
