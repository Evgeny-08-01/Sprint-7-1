package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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

func TestCafeNegative(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)
	requests := []struct {
		request string
		status  int
		message string
	}{
		{"/cafe", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=tula&count=na", http.StatusBadRequest, "incorrect count"},
		{"/cafe?city=omsk", http.StatusBadRequest, "unknown city"},
	}

	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v.request, nil)

		handler.ServeHTTP(response, req)
		assert.Equal(t, v.status, response.Code)
		assert.Equal(t, v.message, strings.TrimSpace(response.Body.String()))
		//fmt.Println(response.Body.String())
		//	fmt.Println(t,http.StatusOK,response.Code)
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
		{100, 5},
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		str := fmt.Sprintf("/cafe?count=%d&city=moscow", v.count)
		req := httptest.NewRequest("GET", str, nil)
		handler.ServeHTTP(response, req)
		require.Equal(t, http.StatusOK, response.Code)
		count_return := len(strings.Split(response.Body.String(), ","))
		if response.Body.String() == "" {
			count_return = 0
		}
		count_return= min(len(cafeList["moscow"]), count_return)
		assert.Equal(t, v.want, count_return)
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
		str := fmt.Sprintf("/cafe?search=%s&city=moscow", v.search)
		req := httptest.NewRequest("GET", str, nil)

		handler.ServeHTTP(response, req)
		require.Equal(t, http.StatusOK, response.Code)
		s := strings.Split(strings.TrimSpace(response.Body.String()), ",")
		count_cafe_return := len(s)
		if response.Body.String() == "" {
			count_cafe_return = 0
		}
		assert.Equal(t, v.wantCount, count_cafe_return)
		for i := 0; i < count_cafe_return; i++ {
			condition := strings.Contains(strings.ToLower(s[i]), v.search)
			assert.True(t, condition)
		}
	}
}
