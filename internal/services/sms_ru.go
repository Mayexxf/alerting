package services

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"path"
)

type SmsRu struct {
	URL    string
	APIKey string
}

func (s *SmsRu) Name() string {
	return "SMS.RU"
}

func (s *SmsRu) Fetch() (Data, error) {
	balance, err := s.getBalance()
	if err != nil {
		return Data{}, err
	}

	if balance > 1000 {
		return Data{Status: 0}, errors.New("0")
	}

	return Data{ServiceName: s.Name(), Balance: balance, Status: 1}, nil
}

func (s *SmsRu) getBalance() (float64, error) {
	u, err := url.Parse(s.URL)
	if err != nil {
		return 0, fmt.Errorf("неверный API_URL: %w", err)
	}

	u.Path = path.Join(u.Path, "my", "balance")

	req, err := http.NewRequest("GET", u.String(), nil)
	if err != nil {
		return 0, err
	}
	req.Header.Add("Accept", "application/json")
	q := req.URL.Query()
	q.Add("api_id", s.APIKey)
	q.Add("json", "1")
	req.URL.RawQuery = q.Encode()

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, err
	}

	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			log.Fatal(err)
		}
	}(resp.Body)
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return 0, fmt.Errorf("API вернул статус %d: %s", resp.StatusCode, string(body))
	}

	var result struct {
		Balance    float64 `json:"balance"`
		Status     string  `json:"status"`
		StatusCode int     `json:"status_code"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		log.Fatal(err)
	}

	return result.Balance, nil

}
