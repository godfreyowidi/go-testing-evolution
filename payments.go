package shop

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

type PaymentClient struct {
	BaseURL    string
	HTTPClient *http.Client
}

func (c *PaymentClient) Charge(
	ctx context.Context,
	orderID string,
	amount int,
) (string, error) {

	payload := struct {
		OrderID string `json:"order_id"`
		Amount  int    `json:"amount"`
	}{
		OrderID: orderID,
		Amount:  amount,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	url := strings.TrimRight(c.BaseURL, "/") + "/payments"

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		url,
		bytes.NewReader(body),
	)
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")

	client := c.HTTPClient
	if client == nil {
		client = http.DefaultClient
	}

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("payment request failed: %w", err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {

	case http.StatusOK:
		var result struct {
			Status string `json:"status"`
		}

		if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
			return "", fmt.Errorf("invalid payment response: %w", err)
		}

		if result.Status != "approved" {
			return "", fmt.Errorf(
				"unknown payment status: %q",
				result.Status,
			)
		}

		return "approved", nil

	case http.StatusPaymentRequired, http.StatusConflict:
		return "declined", nil

	default:
		return "", fmt.Errorf(
			"unknown payment response: HTTP %d",
			resp.StatusCode,
		)
	}
}
