package engi_test

import (
	"context"
	"fmt"
	"net/http/httptest"
	"testing"

	"github.com/kliuchnikovv/engi/definition/parameter/path"
	"github.com/kliuchnikovv/engi/definition/parameter/placing"
	"github.com/kliuchnikovv/engi/definition/validate"
	"github.com/kliuchnikovv/engi/internal/request"
	"github.com/kliuchnikovv/engi/internal/routes"
	"github.com/kliuchnikovv/engi/internal/types"
)

// Look up the last registered group at two table sizes. Registering routes
// and constructing HTTP requests are intentionally outside the timed loop.
func BenchmarkRoute(b *testing.B) {
	for _, n := range []int{1, 100} {
		router := routes.NewTrie[int]()
		router.Add("GET", "/health", 1)
		for i := 0; i < n; i++ {
			router.Add("GET", fmt.Sprintf("/group%03d/{id}", i), 2)
		}
		router.Add("GET", "/assets/*file", 3)

		for _, tc := range []struct {
			name, uri string
			handler   int
		}{
			{"Static", "/health", 1},
			{"Parameter", fmt.Sprintf("/group%03d/42", n-1), 2},
			{"Wildcard", "/assets/css/main.css", 3},
		} {
			b.Run(fmt.Sprintf("%s/%d", tc.name, n), func(b *testing.B) {
				req := request.New(httptest.NewRequest("GET", tc.uri, nil))
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					got, err := router.Get(req, "GET", tc.uri)
					if err != nil || got == nil || *got != tc.handler {
						b.Fatalf("unexpected match for %s: %v, %v", tc.uri, got, err)
					}
				}
			})
		}
	}
}

func BenchmarkIntegerParameter(b *testing.B) {
	for _, tc := range []struct {
		name string
		opts []request.Option
	}{
		{"Parse", nil},
		{"ParseAndValidate", []request.Option{validate.Greater(0), validate.Less(100)}},
	} {
		b.Run(tc.name, func(b *testing.B) {
			ctx := context.Background()
			req := request.New(httptest.NewRequest("GET", "/users/42", nil))
			request.SetParameters(req, placing.InPath, map[string]string{"id": "42"})
			param := path.Integer("id", tc.opts...)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if err := param.Handle(ctx, req, nil); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkResponseMarshal(b *testing.B) {
	payload := &types.ResponseAsObject{}
	payload.SetPayload("hello")
	for _, tc := range []struct {
		name      string
		marshaler types.Marshaler
	}{
		{"JSON", types.NewJSONMarshaler()},
		{"XML", types.NewXMLMarshaler()},
	} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if _, err := tc.marshaler.Marshal(payload); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
