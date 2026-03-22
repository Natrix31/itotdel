package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"itotdel/internal/db"
	"itotdel/internal/migrations"

	"github.com/google/uuid"
)

func TestEquipmentAssignmentFlow(t *testing.T) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		t.Skip("DATABASE_URL is not set")
	}

	ctx := context.Background()
	pool, err := db.NewPool(ctx, databaseURL)
	if err != nil {
		t.Fatalf("db.NewPool: %v", err)
	}
	t.Cleanup(pool.Close)

	// Миграции применяем перед тестами.
	migrationsDir := filepath.Join("..", "..", "migrations")
	if err := migrations.Apply(ctx, pool, migrationsDir); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}

	// Очищаем таблицы, чтобы тесты были повторяемыми.
	if _, err := pool.Exec(ctx, `
		TRUNCATE TABLE assignment_events, equipment, employees RESTART IDENTITY CASCADE;
	`); err != nil {
		t.Fatalf("truncate: %v", err)
	}

	srv := NewServer(pool)
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)

	// 1) Создаём сотрудника.
	empID := uuid.New()
	{
		reqBody := map[string]any{
			"full_name":  "Test User",
			"email":      nil,
			"department": "IT",
		}
		body, _ := json.Marshal(reqBody)
		res, err := httpPostJSON(ts.URL+"/api/v1/employees", body)
		if err != nil {
			t.Fatalf("create employee: %v", err)
		}
		if res.StatusCode != http.StatusCreated {
			t.Fatalf("create employee: status=%d body=%s", res.StatusCode, res.Body.String())
		}
		var created map[string]any
		_ = json.Unmarshal(res.Body.Bytes(), &created)
		// id приходит как строка.
		idStr, _ := created["id"].(string)
		empID, _ = uuid.Parse(idStr)
	}

	// 2) Создаём оборудование.
	eqID := uuid.New()
	inventoryNumber := "inv-" + uuid.New().String()[:8]
	{
		reqBody := map[string]any{
			"inventory_number": inventoryNumber,
			"name":              "Laptop Test",
			"category":         "laptop",
			"status":            "in_stock",
			"serial_number":    "SN-" + uuid.New().String()[:8],
			"notes":             nil,
		}
		body, _ := json.Marshal(reqBody)
		res, err := httpPostJSON(ts.URL+"/api/v1/equipment", body)
		if err != nil {
			t.Fatalf("create equipment: %v", err)
		}
		if res.StatusCode != http.StatusCreated {
			t.Fatalf("create equipment: status=%d body=%s", res.StatusCode, res.Body.String())
		}
		var created map[string]any
		_ = json.Unmarshal(res.Body.Bytes(), &created)
		idStr, _ := created["id"].(string)
		eqID, _ = uuid.Parse(idStr)
	}

	// 3) Выдаём оборудование.
	{
		reqBody := map[string]any{
			"event_type":   "assign",
			"employee_id":  empID,
			"performed_by": "tester",
			"comment":      nil,
		}
		body, _ := json.Marshal(reqBody)
		res, err := httpPostJSON(ts.URL+"/api/v1/equipment/"+eqID.String()+"/events", body)
		if err != nil {
			t.Fatalf("assign event: %v", err)
		}
		if res.StatusCode != http.StatusCreated {
			t.Fatalf("assign event: status=%d body=%s", res.StatusCode, res.Body.String())
		}
	}

	// 4) Проверяем статус в карточке.
	{
		res, err := httpGet(ts.URL+"/api/v1/equipment/"+eqID.String())
		if err != nil {
			t.Fatalf("get equipment: %v", err)
		}
		if res.StatusCode != http.StatusOK {
			t.Fatalf("get equipment: status=%d body=%s", res.StatusCode, res.Body.String())
		}

		var payload struct {
			Equipment struct {
				Status string `json:"status"`
			} `json:"equipment"`
		}
		_ = json.Unmarshal(res.Body.Bytes(), &payload)
		if payload.Equipment.Status != "assigned" {
			t.Fatalf("expected status=assigned, got %q", payload.Equipment.Status)
		}
	}

	// 5) Возвращаем оборудование.
	{
		reqBody := map[string]any{
			"event_type":   "return",
			"employee_id":  nil,
			"performed_by": "tester",
			"comment":      nil,
		}
		body, _ := json.Marshal(reqBody)
		res, err := httpPostJSON(ts.URL+"/api/v1/equipment/"+eqID.String()+"/events", body)
		if err != nil {
			t.Fatalf("return event: %v", err)
		}
		if res.StatusCode != http.StatusCreated {
			t.Fatalf("return event: status=%d body=%s", res.StatusCode, res.Body.String())
		}
	}

	// 6) Проверяем новый статус и историю.
	{
		res, err := httpGet(ts.URL + "/api/v1/equipment/" + eqID.String())
		if err != nil {
			t.Fatalf("get equipment: %v", err)
		}
		if res.StatusCode != http.StatusOK {
			t.Fatalf("get equipment: status=%d body=%s", res.StatusCode, res.Body.String())
		}

		var equipmentPayload struct {
			Equipment struct {
				Status string `json:"status"`
			} `json:"equipment"`
		}
		_ = json.Unmarshal(res.Body.Bytes(), &equipmentPayload)
		if equipmentPayload.Equipment.Status != "in_stock" {
			t.Fatalf("expected status=in_stock, got %q", equipmentPayload.Equipment.Status)
		}

		res, err = httpGet(ts.URL + "/api/v1/equipment/" + eqID.String() + "/events?limit=10&cursor=0")
		if err != nil {
			t.Fatalf("get events: %v", err)
		}
		if res.StatusCode != http.StatusOK {
			t.Fatalf("get events: status=%d body=%s", res.StatusCode, res.Body.String())
		}

		var eventsPayload struct {
			Items []map[string]any `json:"items"`
		}
		_ = json.Unmarshal(res.Body.Bytes(), &eventsPayload)
		if len(eventsPayload.Items) < 2 {
			t.Fatalf("expected at least 2 events, got %d", len(eventsPayload.Items))
		}
	}
}

type httpResponseWithBody struct {
	StatusCode int
	Body       *bytes.Buffer
}

func httpPostJSON(url string, body []byte) (*httpResponseWithBody, error) {
	req, _ := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	buf := new(bytes.Buffer)
	_, _ = buf.ReadFrom(res.Body)
	return &httpResponseWithBody{StatusCode: res.StatusCode, Body: buf}, nil
}

func httpGet(url string) (*httpResponseWithBody, error) {
	req, _ := http.NewRequest(http.MethodGet, url, nil)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	buf := new(bytes.Buffer)
	_, _ = buf.ReadFrom(res.Body)
	return &httpResponseWithBody{StatusCode: res.StatusCode, Body: buf}, nil
}

