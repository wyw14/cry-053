package http

import (
	"bytes"
	"cry-053/internal/audit"
	"cry-053/internal/config"
	"cry-053/internal/repository"
	"cry-053/internal/service"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestUploadRejectsCycleWithoutPersisting(t *testing.T) {
	app := service.NewApplication(repository.NewMemoryStore(), audit.NewLogger(bytes.NewBuffer(nil)))
	router := NewRouter(app, config.Config{Environment: "development"})
	body := []byte(`{"id":"pkg-cycle","label":"demo","sources":[{"name":"alpha","type":"postgres","environment":"development","endpoint":"http://alpha","references":["beta"],"values":{"database":"db","user":"u"}},{"name":"beta","type":"postgres","environment":"development","endpoint":"http://beta","references":["alpha"],"values":{"database":"db","user":"u"}}]}`)
	req := httptest.NewRequest(http.MethodPost, "/api/packages", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)
	if res.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status=%d body=%s", res.Code, res.Body.String())
	}
	if got := len(app.Packages()); got != 0 {
		t.Fatalf("invalid package persisted: %d", got)
	}
}
