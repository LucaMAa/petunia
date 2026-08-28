package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"petunia/internal/dto"
)

type PlaceSearchService interface {
	Search(ctx context.Context, query string) ([]dto.PlaceSearchResult, error)
}

type placeSearchService struct {
	client    *http.Client
	endpoint  string
	userAgent string
	schedule  sync.Mutex
	nextStart time.Time
}

func NewPlaceSearchService() PlaceSearchService {
	userAgent := strings.TrimSpace(os.Getenv("PETUNIA_NOMINATIM_USER_AGENT"))
	if userAgent == "" {
		userAgent = "Petunia/1.0 (OpenStreetMap place search)"
	}
	return &placeSearchService{
		client:    &http.Client{Timeout: 6 * time.Second},
		endpoint:  "https://nominatim.openstreetmap.org/search",
		userAgent: userAgent,
	}
}

func (s *placeSearchService) Search(ctx context.Context, query string) ([]dto.PlaceSearchResult, error) {
	if err := s.waitForRequestSlot(ctx); err != nil {
		return nil, err
	}

	values := url.Values{}
	values.Set("q", strings.TrimSpace(query))
	values.Set("format", "jsonv2")
	values.Set("addressdetails", "1")
	values.Set("limit", "5")

	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		s.endpoint+"?"+values.Encode(),
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("create place search request: %w", err)
	}
	request.Header.Set("Accept", "application/json")
	request.Header.Set("User-Agent", s.userAgent)

	response, err := s.client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("request place search provider: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("place search provider returned status %d", response.StatusCode)
	}

	var results []dto.PlaceSearchResult
	if err := json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&results); err != nil {
		return nil, fmt.Errorf("decode place search response: %w", err)
	}
	return results, nil
}

func (s *placeSearchService) waitForRequestSlot(ctx context.Context) error {
	s.schedule.Lock()
	startAt := time.Now()
	if s.nextStart.After(startAt) {
		startAt = s.nextStart
	}
	s.nextStart = startAt.Add(time.Second)
	s.schedule.Unlock()

	wait := time.Until(startAt)
	if wait <= 0 {
		return nil
	}

	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
