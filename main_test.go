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

// TestCafeCount проверяет корректность обработки параметра count.
func TestCafeCount(t *testing.T) {
	city := "moscow"

	requests := []struct {
		count int
		want  int
	}{
		{count: 0, want: 0},
		{count: 1, want: 1},
		{count: 2, want: 2},
		{count: 100, want: min(100, len(cafeList[city]))},
	}

	for _, tt := range requests {
		req := httptest.NewRequest(
			http.MethodGet,
			"/cafe?city="+city+"&count="+strconv.Itoa(tt.count),
			nil,
		)

		response := httptest.NewRecorder()
		mainHandle(response, req)

		require.Equal(t, http.StatusOK, response.Code, "expected status 200")

		body := strings.TrimSpace(response.Body.String())

		// если тело пустое — кафе не возвращаются
		if body == "" {
			assert.Equal(t, tt.want, 0, "unexpected number of cafes")
			continue
		}

		cafes := strings.Split(body, ",")
		assert.Equal(t, tt.want, len(cafes), "unexpected number of cafes")
	}
}

// TestCafeSearch проверяет работу параметра search.
func TestCafeSearch(t *testing.T) {
	city := "moscow"

	requests := []struct {
		search    string
		wantCount int
	}{
		{search: "фасоль", wantCount: 0},
		{search: "кофе", wantCount: 2},
		{search: "вилка", wantCount: 1},
	}

	for _, tt := range requests {
		req := httptest.NewRequest(
			http.MethodGet,
			"/cafe?city="+city+"&search="+tt.search,
			nil,
		)

		response := httptest.NewRecorder()
		mainHandle(response, req)

		require.Equal(t, http.StatusOK, response.Code, "expected status 200")

		body := strings.TrimSpace(response.Body.String())

		if body == "" {
			assert.Equal(t, tt.wantCount, 0, "unexpected number of cafes")
			continue
		}

		cafes := strings.Split(body, ",")
		assert.Equal(t, tt.wantCount, len(cafes), "unexpected number of cafes")

		for _, cafe := range cafes {
			assert.True(
				t,
				strings.Contains(
					strings.ToLower(cafe),
					strings.ToLower(tt.search),
				),
				"cafe does not contain search substring",
			)
		}
	}
}
