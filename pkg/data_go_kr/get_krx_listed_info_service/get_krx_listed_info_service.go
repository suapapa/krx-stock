package get_krx_listed_info_service

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

const (
	URL = "https://apis.data.go.kr/1160100/service/GetKrxListedInfoService/getItemInfo"
)

// CacheItem represents a cached item with expiration time
type CacheItem struct {
	Items     []*Item
	ExpireAt  time.Time
	ItemCount int
}

// Service struct with cache support
type Service struct {
	apiKey string
	client *http.Client
	cache  map[string]*CacheItem
	mutex  sync.RWMutex
}

// NewService creates a new Service with the given API key.
// Use plain apiKey.
func NewService(apiKey string) *Service {
	// Create a custom HTTP client with TLS configuration
	// Based on curl output, the server uses TLSv1.2 with DHE-RSA-AES256-SHA
	transport := &http.Transport{
		TLSClientConfig: &tls.Config{
			MinVersion: tls.VersionTLS12,
			MaxVersion: tls.VersionTLS12, // Force TLS 1.2 since server uses it
			CipherSuites: []uint16{
				tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384,
				tls.TLS_ECDHE_RSA_WITH_AES_256_CBC_SHA,
				tls.TLS_RSA_WITH_AES_256_GCM_SHA384,
				tls.TLS_RSA_WITH_AES_256_CBC_SHA,
				tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256,
				tls.TLS_ECDHE_RSA_WITH_AES_128_CBC_SHA,
				tls.TLS_RSA_WITH_AES_128_GCM_SHA256,
				tls.TLS_RSA_WITH_AES_128_CBC_SHA,
			},
		},
	}

	client := &http.Client{
		Transport: transport,
		Timeout:   30 * time.Second,
	}

	svc := &Service{
		apiKey: apiKey,
		client: client,
		cache:  make(map[string]*CacheItem),
	}

	// Start cache cleanup goroutine
	go svc.cleanupCache()

	return svc
}

// cleanupCache periodically removes expired cache entries
func (s *Service) cleanupCache() {
	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()

	for range ticker.C {
		s.mutex.Lock()
		now := time.Now()
		for key, item := range s.cache {
			if now.After(item.ExpireAt) {
				delete(s.cache, key)
			}
		}
		s.mutex.Unlock()
	}
}

// getCacheKey generates a cache key from param and key
func (s *Service) getCacheKey(param, key string) string {
	return fmt.Sprintf("%s:%s", param, key)
}

// getFromCache retrieves items from cache if available and not expired
func (s *Service) getFromCache(cacheKey string) ([]*Item, bool) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	item, exists := s.cache[cacheKey]
	if !exists {
		return nil, false
	}

	if time.Now().After(item.ExpireAt) {
		// Cache expired, remove it
		s.mutex.RUnlock()
		s.mutex.Lock()
		delete(s.cache, cacheKey)
		s.mutex.Unlock()
		s.mutex.RLock()
		return nil, false
	}

	return item.Items, true
}

// setCache stores items in cache with expiration time
func (s *Service) setCache(cacheKey string, items []*Item) {
	// Limit cache to 1000 items
	if len(items) > 1000 {
		items = items[:1000]
	}

	cacheItem := &CacheItem{
		Items:     items,
		ExpireAt:  time.Now().Add(12 * time.Hour),
		ItemCount: len(items),
	}

	s.mutex.Lock()
	defer s.mutex.Unlock()

	// If cache is getting too large, remove oldest entries
	if len(s.cache) > 100 {
		oldestKey := ""
		var oldestTime time.Time
		for key, item := range s.cache {
			if oldestKey == "" || item.ExpireAt.Before(oldestTime) {
				oldestKey = key
				oldestTime = item.ExpireAt
			}
		}
		if oldestKey != "" {
			delete(s.cache, oldestKey)
		}
	}

	s.cache[cacheKey] = cacheItem
}

func (s *Service) LikeBaseDate(key string) ([]*Item, error) {
	return s.patchItems("likeBasDt", key)
}

func (s *Service) ShortCode(key string) ([]*Item, error) {
	return s.patchItems("srtnCd", key)
}

func (s *Service) IsinCode(key string) ([]*Item, error) {
	return s.patchItems("isinCd", key)
}

func (s *Service) LikeIsinCode(key string) ([]*Item, error) {
	return s.patchItems("likeIsinCd", key)
}

func (s *Service) ItemName(key string) ([]*Item, error) {
	return s.patchItems("itmsNm", key)
}

func (s *Service) LikeItemName(key string) ([]*Item, error) {
	return s.patchItems("likeItmsNm", key)
}

func (s *Service) CompanyNumber(key string) ([]*Item, error) {
	return s.patchItems("crno", key)
}

func (s *Service) CompanyName(key string) ([]*Item, error) {
	return s.patchItems("corpNm", key)
}

func (s *Service) LikeCompanyName(key string) ([]*Item, error) {
	return s.patchItems("likeCorpNm", key)
}

func (s *Service) patchItems(param, key string) ([]*Item, error) {
	// Generate cache key
	cacheKey := s.getCacheKey(param, key)

	// Try to get from cache first
	if cachedItems, found := s.getFromCache(cacheKey); found {
		return cachedItems, nil
	}

	var pageNo int
	var req *http.Request
	var resp *http.Response
	var err error

	var totItems []*Item

loadNextPage:
	pageNo++
	req, err = s.makeDefaultRequest(pageNo)
	if err != nil {
		return nil, fmt.Errorf("makeDefaultRequest: %w", err)
	}

	q := req.URL.Query()
	q.Add(param, key)
	req.URL.RawQuery = q.Encode()

	resp, err = s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("client.Do: %w", err)
	}
	defer resp.Body.Close()

	jDec := json.NewDecoder(resp.Body)
	var respData Resp
	if err := jDec.Decode(&respData); err != nil {
		return nil, fmt.Errorf("json.Decode: %w", err)
	}

	if err := respData.CheckError(); err != nil {
		return nil, fmt.Errorf("CheckError: %w", err)
	}

	items, err := respData.GetItems()
	if err != nil {
		return nil, fmt.Errorf("GetItems: %w", err)
	}

	totItems = append(totItems, items...)
	if len(totItems) < respData.GetTotalCount() {
		goto loadNextPage
	}

	// remove old items which have same IsinCd
	totItems = removeOldItems(totItems)

	// Store in cache before returning
	s.setCache(cacheKey, totItems)

	return totItems, nil
}

func (s *Service) makeDefaultRequest(pageNo int) (*http.Request, error) {
	req, err := http.NewRequest(http.MethodGet, URL, nil)
	if err != nil {
		return nil, err
	}

	q := req.URL.Query()
	q.Add("serviceKey", s.apiKey)
	q.Add("resultType", "json")
	q.Add("pageNo", fmt.Sprintf("%d", pageNo))
	q.Add("numOfRows", "1000")
	twoDaysBefore := time.Now().AddDate(0, 0, -2)
	q.Add("beginBasDt", twoDaysBefore.Format("20060102"))
	req.URL.RawQuery = q.Encode()

	// log.Printf("makeDefaultRequest: %s", req.URL.String())

	return req, nil
}

func removeOldItems(items []*Item) []*Item {
	// remove old items which have same IsinCd
	itemsMap := make(map[string]*Item)
	for _, item := range items {
		if _, ok := itemsMap[item.IsinCd]; !ok {
			itemsMap[item.IsinCd] = item
		} else {
			if item.BasDt > itemsMap[item.IsinCd].BasDt {
				itemsMap[item.IsinCd] = item
			}
		}
	}

	ret := []*Item{}
	for _, item := range itemsMap {
		ret = append(ret, item)
	}

	return ret
}
