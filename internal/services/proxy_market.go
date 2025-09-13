package services

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strconv"
)

type ProxyMarket struct {
	URL    string
	APIKey string
}

func (s *ProxyMarket) Name() string {
	return "ProxyMarket"
}

func (s *ProxyMarket) Fetch() (Data, error) {
	balanceStr, err := s.getBalance()
	if err != nil {
		return Data{}, fmt.Errorf("%s: %w", s.Name(), err)
	}

	balance, err := strconv.ParseFloat(balanceStr, 64)
	if err != nil {
		return Data{}, fmt.Errorf("%s: не удалось распарсить баланс %w", s.Name(), err)
	}

	if balance > 1000 {
		return Data{Status: 0}, errors.New("0")
	}

	return Data{
		ServiceName: s.Name(),
		Balance:     balance,
		Status:      1,
	}, nil
}

func (s *ProxyMarket) getBalance() (string, error) {
	u, err := url.Parse(s.URL)
	if err != nil {
		return "", fmt.Errorf("неверный API_URL: %w", err)
	}

	u.Path = path.Join(u.Path, "dev-api", "balance", s.APIKey)

	req, err := http.NewRequest(http.MethodGet, u.String(), nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Accept", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("API вернул статус %d: %s", resp.StatusCode, string(body))
	}

	var result struct {
		Balance string `json:"balance"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("ошибка парсинга JSON: %w", err)
	}

	return result.Balance, nil

}
