package requests

import (
	"fmt"
	"frontend/src/config"
	"frontend/src/cookies"
	"io"
	"net/http"
)

func Request(method, endpoint string, data io.Reader) (*http.Response, error) {
	url := fmt.Sprintf("%s%s", config.ApiUrl, endpoint)
	req, err := http.NewRequest(method, url, data)
	if err != nil {
		return nil, err
	}

	if data != nil {
		req.Header.Add("Content-Type", "application/json")
	}

	client := &http.Client{}
	return client.Do(req)
}

func RequestWithAuth(r *http.Request, method, endpoint string, data io.Reader) (*http.Response, error) {
	cookie, err := cookies.Read(r)
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf("%s%s", config.ApiUrl, endpoint)
	req, err := http.NewRequest(method, url, data)
	if err != nil {
		return nil, err
	}

	if data != nil {
		req.Header.Add("Content-Type", "application/json")
	}

	req.Header.Add("Authorization", fmt.Sprintf("Bearer %s", cookie.Token))

	client := &http.Client{}
	return client.Do(req)
}
