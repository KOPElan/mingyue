package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/danielgtaylor/huma/v2"
)

const (
	openMeteoGeoURL      = "https://geocoding-api.open-meteo.com/v1/search"
	openMeteoForecastURL = "https://api.open-meteo.com/v1/forecast"
	weatherCacheTTL      = 15 * time.Minute
)

type WeatherLocation struct {
	Name      string  `json:"name"`
	Admin1    string  `json:"admin1,omitempty"`
	Country   string  `json:"country,omitempty"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type WeatherSearchInput struct {
	Query string `query:"q" minLength:"1"`
	Lang  string `query:"lang" default:"zh"`
}

type WeatherSearchOutput struct {
	Body struct {
		Results []WeatherLocation `json:"results"`
	}
}

type WeatherCurrentData struct {
	Available   bool    `json:"available"`
	City        string  `json:"city,omitempty"`
	TempC       float64 `json:"temp_c"`
	FeelsLikeC  float64 `json:"feels_like_c"`
	Humidity    int     `json:"humidity"`
	WindKMH     float64 `json:"wind_kmh"`
	TempMinC    float64 `json:"temp_min_c"`
	TempMaxC    float64 `json:"temp_max_c"`
	WeatherCode int     `json:"weather_code"`
	IsDay       bool    `json:"is_day"`
	UpdatedAt   string  `json:"updated_at,omitempty"`
	Error       string  `json:"error,omitempty"`
}

type WeatherCurrentOutput struct {
	Body WeatherCurrentData
}

type weatherCacheEntry struct {
	data      WeatherCurrentData
	expiresAt time.Time
}

type weatherCache struct {
	mu      sync.RWMutex
	entries map[string]weatherCacheEntry
}

func (s *Server) getWeatherCache() *weatherCache {
	if s.weatherCache == nil {
		s.weatherCache = &weatherCache{
			entries: make(map[string]weatherCacheEntry),
		}
	}
	return s.weatherCache
}

func (s *Server) registerWeatherRoutes() {
	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "searchWeatherLocations",
		Method:      http.MethodGet,
		Path:        "/api/v1/weather/search",
		Summary:     "通过 Open-Meteo 免费接口搜索城市坐标",
		Tags:        []string{"Weather"},
	}, func(ctx context.Context, input *WeatherSearchInput) (*WeatherSearchOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		q := strings.TrimSpace(input.Query)
		out := &WeatherSearchOutput{}
		out.Body.Results = make([]WeatherLocation, 0)
		if q == "" {
			return out, nil
		}

		lang := strings.TrimSpace(input.Lang)
		if lang == "" {
			lang = "zh"
		}
		reqURL := fmt.Sprintf("%s?name=%s&count=6&language=%s&format=json", openMeteoGeoURL, url.QueryEscape(q), url.QueryEscape(lang))
		reqCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
		defer cancel()

		req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, reqURL, nil)
		if err != nil {
			return nil, huma.Error500InternalServerError(err.Error())
		}
		resp, err := (&http.Client{Timeout: 8 * time.Second}).Do(req)
		if err != nil {
			return nil, huma.Error502BadGateway("无法连接天气地理编码服务")
		}
		defer resp.Body.Close()

		var parsed struct {
			Results []WeatherLocation `json:"results"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
			return nil, huma.Error502BadGateway("解析城市列表失败")
		}
		if parsed.Results != nil {
			out.Body.Results = parsed.Results
		}
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "getCurrentWeather",
		Method:      http.MethodGet,
		Path:        "/api/v1/weather/current",
		Summary:     "获取已配置地区的实时天气（Open-Meteo 免费免 Key，15 分钟缓存）",
		Tags:        []string{"Weather"},
	}, func(ctx context.Context, _ *struct{}) (*WeatherCurrentOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		settings, err := s.deps.Store.GetPortalSettings(ctx)
		if err != nil {
			return nil, huma.Error500InternalServerError("读取门户配置失败")
		}
		if strings.TrimSpace(settings.WeatherCity) == "" && settings.WeatherLat == 0 && settings.WeatherLon == 0 {
			return &WeatherCurrentOutput{Body: WeatherCurrentData{Available: false}}, nil
		}

		cacheKey := fmt.Sprintf("%.2f:%.2f", settings.WeatherLat, settings.WeatherLon)
		wc := s.getWeatherCache()
		wc.mu.RLock()
		if entry, ok := wc.entries[cacheKey]; ok && time.Now().Before(entry.expiresAt) {
			cached := entry.data
			cached.City = settings.WeatherCity
			wc.mu.RUnlock()
			return &WeatherCurrentOutput{Body: cached}, nil
		}
		wc.mu.RUnlock()

		reqURL := fmt.Sprintf(
			"%s?latitude=%.4f&longitude=%.4f&current=temperature_2m,relative_humidity_2m,apparent_temperature,is_day,weather_code,wind_speed_10m&daily=temperature_2m_max,temperature_2m_min&timezone=auto&forecast_days=1",
			openMeteoForecastURL, settings.WeatherLat, settings.WeatherLon,
		)
		reqCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
		defer cancel()

		req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, reqURL, nil)
		if err != nil {
			return &WeatherCurrentOutput{Body: WeatherCurrentData{Available: false, City: settings.WeatherCity, Error: err.Error()}}, nil
		}
		resp, err := (&http.Client{Timeout: 8 * time.Second}).Do(req)
		if err != nil {
			return &WeatherCurrentOutput{Body: WeatherCurrentData{Available: false, City: settings.WeatherCity, Error: "天气服务暂时不可达"}}, nil
		}
		defer resp.Body.Close()

		var parsed struct {
			Current struct {
				Temperature2m       float64 `json:"temperature_2m"`
				RelativeHumidity2m  int     `json:"relative_humidity_2m"`
				ApparentTemperature float64 `json:"apparent_temperature"`
				IsDay               int     `json:"is_day"`
				WeatherCode         int     `json:"weather_code"`
				WindSpeed10m        float64 `json:"wind_speed_10m"`
			} `json:"current"`
			Daily struct {
				Temperature2mMax []float64 `json:"temperature_2m_max"`
				Temperature2mMin []float64 `json:"temperature_2m_min"`
			} `json:"daily"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
			return &WeatherCurrentOutput{Body: WeatherCurrentData{Available: false, City: settings.WeatherCity, Error: "解析天气数据失败"}}, nil
		}

		data := WeatherCurrentData{
			Available:   true,
			City:        settings.WeatherCity,
			TempC:       parsed.Current.Temperature2m,
			FeelsLikeC:  parsed.Current.ApparentTemperature,
			Humidity:    parsed.Current.RelativeHumidity2m,
			WindKMH:     parsed.Current.WindSpeed10m,
			WeatherCode: parsed.Current.WeatherCode,
			IsDay:       parsed.Current.IsDay != 0,
			UpdatedAt:   time.Now().UTC().Format(time.RFC3339),
		}
		if len(parsed.Daily.Temperature2mMin) > 0 {
			data.TempMinC = parsed.Daily.Temperature2mMin[0]
		}
		if len(parsed.Daily.Temperature2mMax) > 0 {
			data.TempMaxC = parsed.Daily.Temperature2mMax[0]
		}

		wc.mu.Lock()
		wc.entries[cacheKey] = weatherCacheEntry{
			data:      data,
			expiresAt: time.Now().Add(weatherCacheTTL),
		}
		wc.mu.Unlock()

		return &WeatherCurrentOutput{Body: data}, nil
	})
}
