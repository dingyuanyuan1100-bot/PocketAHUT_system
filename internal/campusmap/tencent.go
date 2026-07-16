package campusmap

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	campusmapDB "github.com/domye/campus/storage/database/campusmap"
)

const tencentWalkingPath = "/ws/direction/v1/walking/"

type TencentClient struct {
	key, secret string
	client      *http.Client
	baseURL     string
	cacheMu     sync.Mutex
	cache       map[string]tencentCacheEntry
}

func NewTencentClient(key, secret string) *TencentClient {
	return &TencentClient{key: key, secret: secret, client: &http.Client{Timeout: 10 * time.Second}, baseURL: "https://apis.map.qq.com", cache: make(map[string]tencentCacheEntry)}
}

type tencentCacheEntry struct {
	plan      RoutePlanVO
	expiresAt time.Time
}

type tencentDirectionResponse struct {
	Status  int    `json:"status"`
	Message string `json:"message"`
	Result  struct {
		Routes []struct {
			Distance float64   `json:"distance"`
			Duration int       `json:"duration"`
			Polyline []float64 `json:"polyline"`
		} `json:"routes"`
	} `json:"result"`
}

func (c *TencentClient) Walking(ctx context.Context, from, to campusmapDB.GeoPoint) (*RoutePlanVO, error) {
	if c.key == "" {
		return nil, fmt.Errorf("腾讯位置服务 Key 未配置")
	}
	cacheKey := fmt.Sprintf("%.6f,%.6f:%.6f,%.6f", from.Latitude, from.Longitude, to.Latitude, to.Longitude)
	if plan := c.cached(cacheKey); plan != nil {
		return plan, nil
	}
	q := url.Values{}
	q.Set("from", fmt.Sprintf("%.6f,%.6f", from.Latitude, from.Longitude))
	q.Set("to", fmt.Sprintf("%.6f,%.6f", to.Latitude, to.Longitude))
	q.Set("key", c.key)
	q.Set("output", "json")
	if c.secret != "" {
		raw := tencentWalkingPath + "?" + q.Encode() + c.secret
		sum := md5.Sum([]byte(raw))
		q.Set("sig", hex.EncodeToString(sum[:]))
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+tencentWalkingPath+"?"+q.Encode(), nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("腾讯路线接口 HTTP %d", resp.StatusCode)
	}
	var payload tencentDirectionResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}
	if payload.Status != 0 || len(payload.Result.Routes) == 0 {
		return nil, fmt.Errorf("腾讯路线不可用: %s", payload.Message)
	}
	r := payload.Result.Routes[0]
	points, err := decodeTencentPolyline(r.Polyline)
	if err != nil {
		return nil, err
	}
	plan := RoutePlanVO{Engine: "tencent", DistanceMeters: r.Distance, DurationSeconds: r.Duration, Polyline: points, Bounds: routeBounds(points)}
	c.cacheMu.Lock()
	c.cache[cacheKey] = tencentCacheEntry{plan: plan, expiresAt: time.Now().Add(10 * time.Minute)}
	c.cacheMu.Unlock()
	return cloneRoutePlan(plan), nil
}

func (c *TencentClient) cached(key string) *RoutePlanVO {
	c.cacheMu.Lock()
	defer c.cacheMu.Unlock()
	entry, ok := c.cache[key]
	if !ok {
		return nil
	}
	if time.Now().After(entry.expiresAt) {
		delete(c.cache, key)
		return nil
	}
	return cloneRoutePlan(entry.plan)
}

func cloneRoutePlan(plan RoutePlanVO) *RoutePlanVO {
	cloned := plan
	cloned.Polyline = append([]campusmapDB.GeoPoint(nil), plan.Polyline...)
	return &cloned
}

func decodeTencentPolyline(values []float64) ([]campusmapDB.GeoPoint, error) {
	if len(values) < 4 || len(values)%2 != 0 {
		return nil, fmt.Errorf("腾讯路线坐标格式错误")
	}
	copyValues := append([]float64(nil), values...)
	for i := 2; i < len(copyValues); i++ {
		copyValues[i] = copyValues[i-2] + copyValues[i]/1_000_000
	}
	points := make([]campusmapDB.GeoPoint, 0, len(copyValues)/2)
	for i := 0; i < len(copyValues); i += 2 {
		p := campusmapDB.GeoPoint{Latitude: copyValues[i], Longitude: copyValues[i+1]}
		if !validCoordinate(p) {
			return nil, fmt.Errorf("腾讯路线包含非法坐标 %s,%s", strconv.FormatFloat(p.Latitude, 'f', 6, 64), strings.TrimSpace(strconv.FormatFloat(p.Longitude, 'f', 6, 64)))
		}
		points = append(points, p)
	}
	return points, nil
}
