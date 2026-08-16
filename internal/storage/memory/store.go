package memory

import (
	"sync"

	"seedlab/internal/domain"
)

// Store 内存存储实现。
type Store struct {
	mu         sync.RWMutex
	batches    map[string]*domain.Batch
	replicates map[string]*domain.Replicate
}

// NewStore 创建新的内存存储。
func NewStore() *Store {
	return &Store{
		batches:    make(map[string]*domain.Batch),
		replicates: make(map[string]*domain.Replicate),
	}
}

// SaveBatch 保存批次。
func (s *Store) SaveBatch(batch *domain.Batch) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.batches[batch.ID]; exists {
		return ErrBatchExists
	}
	s.batches[batch.ID] = batch
	return nil
}

// GetBatch 获取批次。
func (s *Store) GetBatch(id string) (*domain.Batch, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	b, ok := s.batches[id]
	if !ok {
		return nil, ErrBatchNotFound
	}
	// 返回副本，避免外部修改
	cp := *b
	return &cp, nil
}

// ListBatches 列出所有批次。
func (s *Store) ListBatches() []*domain.Batch {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]*domain.Batch, 0, len(s.batches))
	for _, b := range s.batches {
		cp := *b
		result = append(result, &cp)
	}
	return result
}

// SaveReplicate 保存试验组。
func (s *Store) SaveReplicate(rep *domain.Replicate) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.replicates[rep.ID]; exists {
		return ErrReplicateExists
	}
	s.replicates[rep.ID] = rep
	return nil
}

// GetReplicate 获取试验组。
func (s *Store) GetReplicate(id string) (*domain.Replicate, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.replicates[id]
	if !ok {
		return nil, ErrReplicateNotFound
	}
	// 深拷贝，包括观察记录
	cp := *r
	if r.Observations != nil {
		cp.Observations = make([]domain.Observation, len(r.Observations))
		copy(cp.Observations, r.Observations)
	}
	return &cp, nil
}

// UpdateReplicate 更新试验组（用于追加观察、结束等）。
func (s *Store) UpdateReplicate(rep *domain.Replicate) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.replicates[rep.ID]; !exists {
		return ErrReplicateNotFound
	}
	s.replicates[rep.ID] = rep
	return nil
}

// ListReplicatesByBatch 列出某批次的所有试验组。
func (s *Store) ListReplicatesByBatch(batchID string) []*domain.Replicate {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var result []*domain.Replicate
	for _, r := range s.replicates {
		// 只返回属于指定批次的试验组，避免跨批次混入
		if r.BatchID != batchID {
			continue
		}
		cp := *r
		if r.Observations != nil {
			cp.Observations = make([]domain.Observation, len(r.Observations))
			copy(cp.Observations, r.Observations)
		}
		result = append(result, &cp)
	}
	return result
}

// 错误定义
var (
	ErrBatchExists       = &StorageError{"批次已存在"}
	ErrBatchNotFound     = &StorageError{"批次不存在"}
	ErrReplicateExists   = &StorageError{"试验组已存在"}
	ErrReplicateNotFound = &StorageError{"试验组不存在"}
)

// StorageError 存储错误。
type StorageError struct {
	Msg string
}

func (e *StorageError) Error() string { return e.Msg }
