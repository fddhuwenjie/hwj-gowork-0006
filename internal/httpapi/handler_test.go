package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"seedlab/internal/domain"
	"seedlab/internal/service"
	"seedlab/internal/storage/memory"
)

// testClock 固定时钟，用于测试。
type testClock struct {
	t time.Time
}

func (c testClock) Now() time.Time { return c.t }

func setupHandler(t *testing.T) (*Handler, *service.Service) {
	t.Helper()
	store := memory.NewStore()
	fixedTime := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	svc := service.NewService(store, testClock{t: fixedTime})
	return NewHandler(svc), svc
}

func TestCreateBatchAndReplicate(t *testing.T) {
	h, _ := setupHandler(t)

	// 创建批次
	batchBody := `{"name":"小麦-春","seed_type":"小麦"}`
	req := httptest.NewRequest(http.MethodPost, "/api/batches", bytes.NewBufferString(batchBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("创建批次状态码 = %d, want %d", w.Code, http.StatusCreated)
	}
	var batch domain.Batch
	if err := json.Unmarshal(w.Body.Bytes(), &batch); err != nil {
		t.Fatal(err)
	}
	if batch.Name != "小麦-春" || batch.SeedType != "小麦" {
		t.Errorf("批次字段不正确")
	}

	// 创建试验组
	repBody := `{"seeds_planted":100}`
	req = httptest.NewRequest(http.MethodPost, "/api/batches/"+batch.ID+"/replicates", bytes.NewBufferString(repBody))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("创建试验组状态码 = %d, want %d", w.Code, http.StatusCreated)
	}
	var rep domain.Replicate
	if err := json.Unmarshal(w.Body.Bytes(), &rep); err != nil {
		t.Fatal(err)
	}
	if rep.SeedsPlant != 100 || rep.BatchID != batch.ID {
		t.Errorf("试验组字段不正确")
	}
}

func TestAddObservation_RejectDuplicateDay(t *testing.T) {
	h, svc := setupHandler(t)

	batch, _ := svc.CreateBatch("测试", "种子")
	rep, _ := svc.CreateReplicate(batch.ID, 50)

	obsBody := `{"date":"2025-02-01","germinated_count":10}`
	req := httptest.NewRequest(http.MethodPost, "/api/replicates/"+rep.ID+"/observations", bytes.NewBufferString(obsBody))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("第一次观察状态码 = %d", w.Code)
	}

	// 重复同一天
	req = httptest.NewRequest(http.MethodPost, "/api/replicates/"+rep.ID+"/observations", bytes.NewBufferString(obsBody))
	w = httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("重复观察状态码 = %d, want %d", w.Code, http.StatusBadRequest)
	}
}

func TestAddObservation_RejectDecreaseOrOverflow(t *testing.T) {
	h, svc := setupHandler(t)

	batch, _ := svc.CreateBatch("测试", "种子")
	rep, _ := svc.CreateReplicate(batch.ID, 100)

	// 添加20
	obsBody := `{"date":"2025-03-01","germinated_count":20}`
	req := httptest.NewRequest(http.MethodPost, "/api/replicates/"+rep.ID+"/observations", bytes.NewBufferString(obsBody))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("添加20状态码 = %d", w.Code)
	}

	// 下降到15
	obsBody = `{"date":"2025-03-02","germinated_count":15}`
	req = httptest.NewRequest(http.MethodPost, "/api/replicates/"+rep.ID+"/observations", bytes.NewBufferString(obsBody))
	w = httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("下降观察状态码 = %d, want %d", w.Code, http.StatusBadRequest)
	}

	// 超过100
	obsBody = `{"date":"2025-03-03","germinated_count":101}`
	req = httptest.NewRequest(http.MethodPost, "/api/replicates/"+rep.ID+"/observations", bytes.NewBufferString(obsBody))
	w = httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("超量观察状态码 = %d, want %d", w.Code, http.StatusBadRequest)
	}
}

func TestFinishReplicate_RejectObservationAfterFinish(t *testing.T) {
	h, svc := setupHandler(t)

	batch, _ := svc.CreateBatch("测试", "种子")
	rep, _ := svc.CreateReplicate(batch.ID, 50)

	// 结束
	req := httptest.NewRequest(http.MethodPost, "/api/replicates/"+rep.ID+"/finish", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("结束试验状态码 = %d", w.Code)
	}

	// 尝试添加观察
	obsBody := `{"date":"2025-04-01","germinated_count":30}`
	req = httptest.NewRequest(http.MethodPost, "/api/replicates/"+rep.ID+"/observations", bytes.NewBufferString(obsBody))
	w = httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("结束后添加观察状态码 = %d, want %d", w.Code, http.StatusBadRequest)
	}
}

func TestBatchSummaryOnlyFinishedReplicates(t *testing.T) {
	_, svc := setupHandler(t)

	batch, _ := svc.CreateBatch("小麦", "小麦")
	rep1, _ := svc.CreateReplicate(batch.ID, 100)
	rep2, _ := svc.CreateReplicate(batch.ID, 200)
	rep3, _ := svc.CreateReplicate(batch.ID, 300)

	// rep1 结束，萌发80
	svc.AddObservation(rep1.ID, time.Date(2025, 5, 1, 0, 0, 0, 0, time.UTC), 80)
	svc.FinishReplicate(rep1.ID)

	// rep2 未结束，萌发150
	svc.AddObservation(rep2.ID, time.Date(2025, 5, 1, 0, 0, 0, 0, time.UTC), 150)

	// rep3 结束，萌发270
	svc.AddObservation(rep3.ID, time.Date(2025, 5, 1, 0, 0, 0, 0, time.UTC), 270)
	svc.FinishReplicate(rep3.ID)

	summary, err := svc.GetBatchSummary(batch.ID)
	if err != nil {
		t.Fatal(err)
	}
	if summary.FinishedReplicates != 2 {
		t.Errorf("FinishedReplicates = %d, want 2", summary.FinishedReplicates)
	}
	if summary.TotalSeedsPlanted != 100+300 {
		t.Errorf("TotalSeedsPlanted = %d, want 400", summary.TotalSeedsPlanted)
	}
	if summary.TotalGerminated != 80+270 {
		t.Errorf("TotalGerminated = %d, want 350", summary.TotalGerminated)
	}
	expectedRate := 350.0 / 400.0 * 100.0
	if summary.GerminationRate != expectedRate {
		t.Errorf("GerminationRate = %f, want %f", summary.GerminationRate, expectedRate)
	}
}
