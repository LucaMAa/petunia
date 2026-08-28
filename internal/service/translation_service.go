package service

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

type TranslationService struct {
	redis *redis.Client
	base  string
}

func NewTranslationService(r *redis.Client) *TranslationService {
	base := "translations"
	if v := os.Getenv("TRANSLATIONS_DIR"); v != "" {
		base = v
	}
	return &TranslationService{redis: r, base: base}
}

func (s *TranslationService) GetTranslations(ctx context.Context, locale string) (map[string]string, error) {
	out := make(map[string]string)
	if s.redis != nil {
		key := "translations:" + locale
		if v, err := s.redis.Get(ctx, key).Result(); err == nil {
			_ = json.Unmarshal([]byte(v), &out)
			return out, nil
		}
	}

	locales := []string{locale}
	switch strings.ToLower(locale) {
	case "it", "it-it":
		locales = []string{"it-IT", "it"}
	case "en", "en-us", "en-en":
		locales = []string{"en-US", "en"}
	default:
		if len(locale) >= 2 {
			locales = append(locales, locale[:2])
		}
	}

	tryPaths := make([]string, 0, len(locales))
	for _, candidate := range locales {
		tryPaths = append(tryPaths, filepath.Join(s.base, candidate+".json"))
	}

	for _, p := range tryPaths {
		if _, err := os.Stat(p); err == nil {
			b, err := os.ReadFile(p) // nolint:gosec
			if err == nil {
				_ = json.Unmarshal(b, &out)
				if s.redis != nil {
					if jb, err := json.Marshal(out); err == nil {
						_ = s.redis.Set(ctx, "translations:"+locale, jb, 24*time.Hour).Err()
					}
				}
				return out, nil
			}
		}
	}

	return out, nil
}
