package cmd

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/archetypon/e-roga/internal/workout"
)

func TestWorkoutRouterListsWorkoutsByUserPath(t *testing.T) {
	routerBuilder := NewRouterBuilder()
	routerBuilder.SetWorkoutRouter(workout.NewHandler(nil))

	routes := routerBuilder.Build().Routes()
	foundUserRoute := false
	foundQueryRoute := false
	for _, route := range routes {
		if route.Method != http.MethodGet {
			continue
		}
		switch route.Path {
		case "/api/v1/users/:userId/workouts":
			foundUserRoute = true
		case "/api/v1/workouts":
			foundQueryRoute = true
		}
	}

	if !foundUserRoute {
		t.Error("GET /api/v1/users/:userId/workouts route was not registered")
	}
	if foundQueryRoute {
		t.Error("GET /api/v1/workouts query route should not be registered")
	}
}

func TestStaticRouter(t *testing.T) {
	staticRoot := t.TempDir()
	if err := os.Mkdir(filepath.Join(staticRoot, "assets"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(staticRoot, "index.html"), []byte("<html>app</html>"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(staticRoot, "assets", "app.js"), []byte("export {};"), 0o644); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name           string
		path           string
		accept         string
		wantStatus     int
		wantBody       string
		wantHTMLMIME   bool
		wantJavaScript bool
	}{
		{
			name:           "existing JavaScript asset",
			path:           "/assets/app.js",
			accept:         "*/*",
			wantStatus:     http.StatusOK,
			wantBody:       "export {};",
			wantJavaScript: true,
		},
		{
			name:         "missing JavaScript asset",
			path:         "/assets/missing.js",
			accept:       "text/html",
			wantStatus:   http.StatusNotFound,
			wantHTMLMIME: false,
		},
		{
			name:         "unknown API route",
			path:         "/api/v1/missing",
			accept:       "text/html",
			wantStatus:   http.StatusNotFound,
			wantHTMLMIME: false,
		},
		{
			name:         "client-side route",
			path:         "/calendar",
			accept:       "text/html",
			wantStatus:   http.StatusOK,
			wantBody:     "<html>app</html>",
			wantHTMLMIME: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			routerBuilder := NewRouterBuilder()
			routerBuilder.setStaticRouter(staticRoot)

			request := httptest.NewRequest(http.MethodGet, test.path, nil)
			request.Header.Set("Accept", test.accept)
			response := httptest.NewRecorder()

			routerBuilder.Build().ServeHTTP(response, request)

			if response.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d", response.Code, test.wantStatus)
			}
			if body := response.Body.String(); body != test.wantBody {
				t.Fatalf("body = %q, want %q", body, test.wantBody)
			}
			isHTMLMIME := strings.HasPrefix(response.Header().Get("Content-Type"), "text/html")
			if isHTMLMIME != test.wantHTMLMIME {
				t.Fatalf("HTML MIME = %t, want %t (Content-Type: %q)", isHTMLMIME, test.wantHTMLMIME, response.Header().Get("Content-Type"))
			}
			if test.wantJavaScript && !strings.Contains(response.Header().Get("Content-Type"), "javascript") {
				t.Fatalf("Content-Type = %q, want JavaScript MIME", response.Header().Get("Content-Type"))
			}
		})
	}
}
