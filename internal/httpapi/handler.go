package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"seedlab/internal/service"
)

// Handler HTTP API 处理器。
type Handler struct {
	svc *service.Service
}

// NewHandler 创建处理器。
func NewHandler(svc *service.Service) *Handler {
	return &Handler{svc: svc}
}

// ServeHTTP 路由分发。
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	path := strings.TrimPrefix(r.URL.Path, "/api")
	if path == "" {
		path = "/"
	}

	switch {
	case path == "/batches" && r.Method == http.MethodPost:
		h.createBatch(w, r)
	case path == "/batches" && r.Method == http.MethodGet:
		h.listBatches(w, r)
	case strings.HasPrefix(path, "/batches/") && strings.HasSuffix(path, "/replicates") && r.Method == http.MethodPost:
		batchID := strings.TrimSuffix(strings.TrimPrefix(path, "/batches/"), "/replicates")
		h.createReplicate(w, r, batchID)
	case strings.HasPrefix(path, "/batches/") && strings.HasSuffix(path, "/replicates") && r.Method == http.MethodGet:
		batchID := strings.TrimSuffix(strings.TrimPrefix(path, "/batches/"), "/replicates")
		h.listReplicates(w, r, batchID)
	case strings.HasPrefix(path, "/batches/") && strings.HasSuffix(path, "/summary") && r.Method == http.MethodGet:
		batchID := strings.TrimSuffix(strings.TrimPrefix(path, "/batches/"), "/summary")
		h.batchSummary(w, r, batchID)
	case strings.HasPrefix(path, "/replicates/") && strings.HasSuffix(path, "/observations") && r.Method == http.MethodPost:
		repID := strings.TrimSuffix(strings.TrimPrefix(path, "/replicates/"), "/observations")
		h.addObservation(w, r, repID)
	case strings.HasPrefix(path, "/replicates/") && strings.HasSuffix(path, "/finish") && r.Method == http.MethodPost:
		repID := strings.TrimSuffix(strings.TrimPrefix(path, "/replicates/"), "/finish")
		h.finishReplicate(w, r, repID)
	case strings.HasPrefix(path, "/replicates/") && r.Method == http.MethodGet:
		repID := strings.TrimPrefix(path, "/replicates/")
		h.getReplicate(w, r, repID)
	default:
		h.writeError(w, http.StatusNotFound, "接口不存在")
	}
}

// createBatch 处理 POST /api/batches
func (h *Handler) createBatch(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name     string `json:"name"`
		SeedType string `json:"seed_type"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "请求体格式错误")
		return
	}
	batch, err := h.svc.CreateBatch(req.Name, req.SeedType)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	h.writeJSON(w, http.StatusCreated, batch)
}

// listBatches 处理 GET /api/batches
func (h *Handler) listBatches(w http.ResponseWriter, r *http.Request) {
	summaries, err := h.svc.ListBatchesWithSummary()
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	h.writeJSON(w, http.StatusOK, summaries)
}

// createReplicate 处理 POST /api/batches/{batchID}/replicates
func (h *Handler) createReplicate(w http.ResponseWriter, r *http.Request, batchID string) {
	var req struct {
		SeedsPlanted int `json:"seeds_planted"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "请求体格式错误")
		return
	}
	rep, err := h.svc.CreateReplicate(batchID, req.SeedsPlanted)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	h.writeJSON(w, http.StatusCreated, rep)
}

// listReplicates 处理 GET /api/batches/{batchID}/replicates
func (h *Handler) listReplicates(w http.ResponseWriter, r *http.Request, batchID string) {
	reps, err := h.svc.ListReplicatesByBatch(batchID)
	if err != nil {
		h.writeError(w, http.StatusNotFound, err.Error())
		return
	}
	h.writeJSON(w, http.StatusOK, reps)
}

// batchSummary 处理 GET /api/batches/{batchID}/summary
func (h *Handler) batchSummary(w http.ResponseWriter, r *http.Request, batchID string) {
	summary, err := h.svc.GetBatchSummary(batchID)
	if err != nil {
		h.writeError(w, http.StatusNotFound, err.Error())
		return
	}
	h.writeJSON(w, http.StatusOK, summary)
}

// addObservation 处理 POST /api/replicates/{repID}/observations
func (h *Handler) addObservation(w http.ResponseWriter, r *http.Request, repID string) {
	var req struct {
		Date            string `json:"date"`
		GerminatedCount int    `json:"germinated_count"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "请求体格式错误")
		return
	}
	date, err := time.Parse("2006-01-02", req.Date)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "日期格式必须为 YYYY-MM-DD")
		return
	}
	rep, err := h.svc.AddObservation(repID, date, req.GerminatedCount)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	h.writeJSON(w, http.StatusOK, rep)
}

// finishReplicate 处理 POST /api/replicates/{repID}/finish
func (h *Handler) finishReplicate(w http.ResponseWriter, r *http.Request, repID string) {
	rep, err := h.svc.FinishReplicate(repID)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	h.writeJSON(w, http.StatusOK, rep)
}

// getReplicate 处理 GET /api/replicates/{repID}
func (h *Handler) getReplicate(w http.ResponseWriter, r *http.Request, repID string) {
	rep, err := h.svc.GetReplicate(repID)
	if err != nil {
		h.writeError(w, http.StatusNotFound, err.Error())
		return
	}
	h.writeJSON(w, http.StatusOK, rep)
}

// writeJSON 写入 JSON 响应。
func (h *Handler) writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		// 编码失败，记录日志但无法再修改响应头
		// 忽略
	}
}

// writeError 写入错误 JSON。
func (h *Handler) writeError(w http.ResponseWriter, status int, msg string) {
	h.writeJSON(w, status, map[string]string{"error": msg})
}

// 确保导入 errors 但未使用？已使用
var _ = errors.New
