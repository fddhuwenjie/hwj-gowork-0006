package memory

import (
	"testing"

	"seedlab/internal/domain"
)

func TestStoreSaveAndGetBatch(t *testing.T) {
	store := NewStore()
	batch := &domain.Batch{ID: "b1", Name: "test", SeedType: "type"}
	err := store.SaveBatch(batch)
	if err != nil {
		t.Fatal(err)
	}
	got, err := store.GetBatch("b1")
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != "b1" || got.Name != "test" {
		t.Errorf("批次读取不正确")
	}
}

func TestStoreDuplicateBatch(t *testing.T) {
	store := NewStore()
	batch := &domain.Batch{ID: "b1", Name: "test"}
	store.SaveBatch(batch)
	err := store.SaveBatch(batch)
	if err != ErrBatchExists {
		t.Errorf("期望 ErrBatchExists, 得到 %v", err)
	}
}

func TestStoreReplicateOperations(t *testing.T) {
	store := NewStore()
	rep := &domain.Replicate{ID: "r1", BatchID: "b1", SeedsPlant: 50}
	err := store.SaveReplicate(rep)
	if err != nil {
		t.Fatal(err)
	}
	got, err := store.GetReplicate("r1")
	if err != nil {
		t.Fatal(err)
	}
	if got.SeedsPlant != 50 {
		t.Errorf("SeedsPlant 不正确")
	}

	// 更新
	rep.Finished = true
	err = store.UpdateReplicate(rep)
	if err != nil {
		t.Fatal(err)
	}
	got, _ = store.GetReplicate("r1")
	if !got.Finished {
		t.Errorf("更新后 Finished 应为 true")
	}
}

// TestStoreListReplicatesByBatchFiltersByBatch 复现并验证：
// ListReplicatesByBatch 必须只返回指定批次的试验组，不能混入其他批次。
func TestStoreListReplicatesByBatchFiltersByBatch(t *testing.T) {
	store := NewStore()
	store.SaveBatch(&domain.Batch{ID: "b1", Name: "第一批"})
	store.SaveBatch(&domain.Batch{ID: "b2", Name: "第二批"})
	store.SaveReplicate(&domain.Replicate{ID: "r1", BatchID: "b1", SeedsPlant: 100})
	store.SaveReplicate(&domain.Replicate{ID: "r2", BatchID: "b2", SeedsPlant: 200})

	reps := store.ListReplicatesByBatch("b1")
	if len(reps) != 1 {
		t.Fatalf("ListReplicatesByBatch(b1) 返回 %d 个试验组, want 1 (跨批次混入): %+v", len(reps), reps)
	}
	if reps[0].ID != "r1" {
		t.Errorf("ListReplicatesByBatch(b1) 返回 %q, want r1", reps[0].ID)
	}
	if reps[0].BatchID != "b1" {
		t.Errorf("ListReplicatesByBatch(b1) 返回 BatchID=%q, want b1", reps[0].BatchID)
	}
}
