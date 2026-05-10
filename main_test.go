package main

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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

	requests := []struct {
		count int // передаваемое значение count
		want  int // ожидаемое количество кафе в ответе
	}{
		{0, 0},
		{1, 1},
		{2, 2},
		{100, 3},
	}

	for _, v := range requests {
		response := httptest.NewRecorder()
		url := "/cafe?city=tula&count=" + strconv.Itoa(v.count)
		req := httptest.NewRequest("GET", url, nil)

		handler.ServeHTTP(response, req)

		respBody := strings.TrimSpace(response.Body.String())
		receivedCount := 0
		if respBody != "" {
			receivedCount = len(strings.Split(respBody, ","))
		}

		assert.Equal(t, v.want, receivedCount)
		require.Equal(t, http.StatusOK, response.Code)
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		search    string // передаваемое значение search
		wantCount int    // ожидаемое количество кафе в ответе
	}{
		{"фасоль", 0},
		{"кофе", 2},
		{"вилка", 1},
	}

	for _, v := range requests {
		response := httptest.NewRecorder()
		url := "/cafe?city=moscow&search=" + v.search
		req := httptest.NewRequest("GET", url, nil)

		handler.ServeHTTP(response, req)

		respBody := strings.TrimSpace(response.Body.String())
		receivedCount := 0
		if respBody == "" {
			assert.Equal(t, v.wantCount, receivedCount)
			continue
		}
		respBodySlice := strings.Split(respBody, ",")
		receivedCount = len(respBodySlice)

		lowerSearsh := strings.ToLower(v.search)
		for _, r := range respBodySlice {
			lowerResp := strings.ToLower(r)
			assert.Equal(t, true, strings.Contains(lowerResp, lowerSearsh))
		}

		assert.Equal(t, v.wantCount, receivedCount)
		require.Equal(t, http.StatusOK, response.Code)
	}
}
