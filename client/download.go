package main

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

var ErrNotFound = errors.New("not found")

func downloader(url string) ([]byte, error) {
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("downloader error: %w", err)
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	default:
		return nil, fmt.Errorf("solicitação invalida: %s", resp.Status)
	case 404:
		return nil, ErrNotFound
	case 200:

		data, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("failed to read response body: %w", err)
		}
		return data, nil

	}
}
