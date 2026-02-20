package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func splitCafeResponse(body string) []string {
	if strings.TrimSpace(body) == "" {
		return []string{}
	}

	return strings.Split(body, ",")
}

func TestCafeNegative(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		request string
		status  int
		message string
	}{
		{"/cafe", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=omsk", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=tula&count=na", http.StatusBadRequest, "incorrect count"},
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v.request, nil)
		handler.ServeHTTP(response, req)

		assert.Equal(t, v.status, response.Code)
		assert.Equal(t, v.message, strings.TrimSpace(response.Body.String()))
	}
}

func TestCafeWhenOk(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []string{
		"/cafe?count=2&city=moscow",
		"/cafe?city=tula",
		"/cafe?city=moscow&search=ложка",
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v, nil)

		handler.ServeHTTP(response, req)

		assert.Equal(t, http.StatusOK, response.Code)
	}
}

func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)
	totalMoscowCafe := len(cafeList["moscow"])

	requests := []struct {
		count int
		want  int
	}{
		{count: 0, want: 0},
		{count: 1, want: 1},
		{count: 2, want: 2},
		{count: 100, want: min(100, totalMoscowCafe)},
	}

	for _, tt := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest(
			"GET",
			fmt.Sprintf("/cafe?city=moscow&count=%d", tt.count),
			nil,
		)

		handler.ServeHTTP(response, req)

		require.Equal(t, http.StatusOK, response.Code)

		cafes := splitCafeResponse(response.Body.String())
		assert.Len(t, cafes, tt.want)
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		search    string
		wantCount int
	}{
		{search: "фасоль", wantCount: 0},
		{search: "кофе", wantCount: 2},
		{search: "вилка", wantCount: 1},
	}

	for _, tt := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest(
			"GET",
			"/cafe?city=moscow&search="+url.QueryEscape(tt.search),
			nil,
		)

		handler.ServeHTTP(response, req)

		require.Equal(t, http.StatusOK, response.Code)

		cafes := splitCafeResponse(response.Body.String())
		assert.Len(t, cafes, tt.wantCount)

		for _, cafe := range cafes {
			assert.True(t, strings.Contains(strings.ToLower(cafe), strings.ToLower(tt.search)))
		}
	}
}
