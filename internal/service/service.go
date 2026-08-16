package service

import (
	"errors"
	"fmt"
	"sync/atomic"
	"time"

	"seedlab/internal/clock"
	"seedlab/internal/domain"
	"seedlab/internal/storage/memory"
)

// Service 业务逻辑。
type Service struct {
	store *memory.Store
	clock clock.Clock
}

// NewService 创建服务。
func NewService(store *memory.Store, c clock.Clock) *Service {
	return &Service{store: store, clock: c}
}

// CreateBatch 创建批次。
func (s *Service) CreateBatch(name, seedType string) (*domain.Batch, error) {
	if name == "" || seedType == "" {
		return nil, errors.New("批次名称和种子类型不能为空")
	}
	batch := &domain.Batch{
		ID:        generateID("batch"),
		Name:      name,
		SeedType:  seedType,
		CreatedAt: s.clock.Now().UTC(),
	}
	if err := s.store.SaveBatch(batch); err != nil {
		return nil, err
	}
	return batch, nil
}

// CreateReplicate 创建重复试验组。
func (s *Service) CreateReplicate(batchID string, seedsPlanted int) (*domain.Replicate, error) {
	if seedsPlanted <= 0 {
		return nil, errors.New("投放种子数必须为正整数")
	}
	// 验证批次存在
	if _, err := s.store.GetBatch(batchID); err != nil {
		return nil, err
	}
	rep := &domain.Replicate{
		ID:         generateID("rep"),
		BatchID:    batchID,
		SeedsPlant: seedsPlanted,
		CreatedAt:  s.clock.Now().UTC(),
		Finished:   false,
	}
	if err := s.store.SaveReplicate(rep); err != nil {
		return nil, err
	}
	return rep, nil
}

// AddObservation 添加观察记录。
func (s *Service) AddObservation(repID string, date time.Time, germinatedCount int) (*domain.Replicate, error) {
	if germinatedCount < 0 {
		return nil, errors.New("萌发数不能为负")
	}
	rep, err := s.store.GetReplicate(repID)
	if err != nil {
		return nil, err
	}
	if rep.Finished {
		return nil, errors.New("试验组已结束，不能追加观察")
	}
	// 解析日期（只保留年月日）
	obsDate := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	// 检查同一天是否已有记录
	for _, obs := range rep.Observations {
		if sameDay(obs.Date, obsDate) {
			return nil, errors.New("同一天不能重复记录")
		}
	}
	// 累计约束：不能下降且不能超过投放数
	if len(rep.Observations) > 0 {
		last := rep.Observations[len(rep.Observations)-1]
		if !obsDate.After(last.Date) {
			return nil, errors.New("观察日期必须晚于最近一次记录")
		}
		lastCount := last.GerminatedCount
		if germinatedCount < lastCount {
			return nil, errors.New("累计萌发数不能下降")
		}
	}
	// 累计约束：不能下降且不能超过投放数（等于投放数即全部萌发，应允许）
	if germinatedCount > rep.SeedsPlant {
		return nil, errors.New("累计萌发数不能超过投放种子数")
	}
	// 追加记录
	rep.Observations = append(rep.Observations, domain.Observation{
		Date:            obsDate,
		GerminatedCount: germinatedCount,
	})
	if err := s.store.UpdateReplicate(rep); err != nil {
		return nil, err
	}
	return rep, nil
}

// FinishReplicate 结束试验组。
func (s *Service) FinishReplicate(repID string) (*domain.Replicate, error) {
	rep, err := s.store.GetReplicate(repID)
	if err != nil {
		return nil, err
	}
	if rep.Finished {
		return nil, errors.New("试验组已结束")
	}
	now := s.clock.Now().UTC()
	rep.Finished = true
	rep.FinishedAt = &now
	if err := s.store.UpdateReplicate(rep); err != nil {
		return nil, err
	}
	return rep, nil
}

// GetReplicate 获取试验组详情。
func (s *Service) GetReplicate(repID string) (*domain.Replicate, error) {
	return s.store.GetReplicate(repID)
}

// ListBatches 列出所有批次及汇总。
func (s *Service) ListBatchesWithSummary() ([]domain.BatchSummary, error) {
	batches := s.store.ListBatches()
	result := make([]domain.BatchSummary, 0, len(batches))
	for _, b := range batches {
		summary, err := s.GetBatchSummary(b.ID)
		if err != nil {
			return nil, err
		}
		result = append(result, summary)
	}
	return result, nil
}

// GetBatchSummary 获取批次汇总。
func (s *Service) GetBatchSummary(batchID string) (domain.BatchSummary, error) {
	batch, err := s.store.GetBatch(batchID)
	if err != nil {
		return domain.BatchSummary{}, err
	}
	reps := s.store.ListReplicatesByBatch(batchID)
	var totalSeeds, totalGerminated, finishedCount int
	for _, r := range reps {
		if r.Finished {
			finishedCount++
			totalSeeds += r.SeedsPlant
			if len(r.Observations) > 0 {
				// 取最后一条观察记录的萌发数作为最终萌发数
				totalGerminated += r.Observations[len(r.Observations)-1].GerminatedCount
			}
		}
	}
	var rate float64
	if totalSeeds > 0 {
		rate = float64(totalGerminated) / float64(totalSeeds) * 100.0
	}
	return domain.BatchSummary{
		BatchID:            batch.ID,
		BatchName:          batch.Name,
		SeedType:           batch.SeedType,
		TotalReplicates:    len(reps),
		FinishedReplicates: finishedCount,
		TotalSeedsPlanted:  totalSeeds,
		TotalGerminated:    totalGerminated,
		GerminationRate:    rate,
	}, nil
}

// ListReplicatesByBatch 列出试验组。
func (s *Service) ListReplicatesByBatch(batchID string) ([]*domain.Replicate, error) {
	if _, err := s.store.GetBatch(batchID); err != nil {
		return nil, err
	}
	return s.store.ListReplicatesByBatch(batchID), nil
}

// 辅助函数
var idSequence atomic.Uint64

func generateID(prefix string) string {
	return fmt.Sprintf("%s-%d-%d", prefix, time.Now().UnixNano(), idSequence.Add(1))
}

func sameDay(a, b time.Time) bool {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	return ay == by && am == bm && ad == bd
}
