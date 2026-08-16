package service

import (
	"testing"
	"time"

	"seedlab/internal/storage/memory"
)

type fixedClock struct {
	t time.Time
}

func (c fixedClock) Now() time.Time { return c.t }

func newTestService(t *testing.T) *Service {
	t.Helper()
	store := memory.NewStore()
	c := fixedClock{t: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)}
	return NewService(store, c)
}

func TestAddObservation_RejectDuplicateDate(t *testing.T) {
	svc := newTestService(t)
	batch, _ := svc.CreateBatch("b", "s")
	rep, _ := svc.CreateReplicate(batch.ID, 100)

	date := time.Date(2025, 2, 1, 0, 0, 0, 0, time.UTC)
	_, err := svc.AddObservation(rep.ID, date, 20)
	if err != nil {
		t.Fatal(err)
	}
	_, err = svc.AddObservation(rep.ID, date, 30)
	if err == nil {
		t.Fatal("期望重复日期错误，但没有错误")
	}
}

func TestAddObservation_RejectDecrease(t *testing.T) {
	svc := newTestService(t)
	batch, _ := svc.CreateBatch("b", "s")
	rep, _ := svc.CreateReplicate(batch.ID, 100)

	date1 := time.Date(2025, 3, 1, 0, 0, 0, 0, time.UTC)
	date2 := time.Date(2025, 3, 2, 0, 0, 0, 0, time.UTC)
	svc.AddObservation(rep.ID, date1, 50)
	_, err := svc.AddObservation(rep.ID, date2, 40)
	if err == nil {
		t.Fatal("期望累计下降错误，但没有错误")
	}
}

func TestAddObservation_RejectOutOfOrderDate(t *testing.T) {
	svc := newTestService(t)
	batch, _ := svc.CreateBatch("b", "s")
	rep, _ := svc.CreateReplicate(batch.ID, 100)

	later := time.Date(2025, 3, 2, 0, 0, 0, 0, time.UTC)
	earlier := time.Date(2025, 3, 1, 0, 0, 0, 0, time.UTC)
	if _, err := svc.AddObservation(rep.ID, later, 50); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AddObservation(rep.ID, earlier, 60); err == nil {
		t.Fatal("期望拒绝早于最近观察日的记录，但没有错误")
	}
}

func TestAddObservation_RejectOverflow(t *testing.T) {
	svc := newTestService(t)
	batch, _ := svc.CreateBatch("b", "s")
	rep, _ := svc.CreateReplicate(batch.ID, 100)

	date := time.Date(2025, 4, 1, 0, 0, 0, 0, time.UTC)
	_, err := svc.AddObservation(rep.ID, date, 101)
	if err == nil {
		t.Fatal("期望超过投放数错误，但没有错误")
	}
}

func TestAddObservation_AllowsFullGermination(t *testing.T) {
	svc := newTestService(t)
	batch, _ := svc.CreateBatch("b", "s")
	rep, _ := svc.CreateReplicate(batch.ID, 100)
	date := time.Date(2025, 4, 1, 0, 0, 0, 0, time.UTC)
	updated, err := svc.AddObservation(rep.ID, date, 100)
	if err != nil {
		t.Fatalf("全部萌发应被接受: %v", err)
	}
	if got := updated.Observations[0].GerminatedCount; got != 100 {
		t.Fatalf("萌发数 = %d, want 100", got)
	}
}

// TestAddObservation_IncrementalToFullGermination 验证递增记录直到恰好全部萌发的完整流程：
// 每条观察的累计萌发数逐日递增，最后一条恰好等于投放种子数（100% 萌发）应被接受，
// 超过投放数（101）仍应被拒绝。这是用户报告的边界场景的回归用例。
func TestAddObservation_IncrementalToFullGermination(t *testing.T) {
	svc := newTestService(t)
	batch, _ := svc.CreateBatch("b", "s")
	rep, _ := svc.CreateReplicate(batch.ID, 100)

	d1 := time.Date(2025, 4, 1, 0, 0, 0, 0, time.UTC)
	d2 := time.Date(2025, 4, 2, 0, 0, 0, 0, time.UTC)
	d3 := time.Date(2025, 4, 3, 0, 0, 0, 0, time.UTC)
	d4 := time.Date(2025, 4, 4, 0, 0, 0, 0, time.UTC)

	// 递增记录：50 -> 80 -> 100（恰好全部萌发）
	for i, step := range []struct {
		date  time.Time
		count int
	}{
		{d1, 50},
		{d2, 80},
		{d3, 100},
	} {
		updated, err := svc.AddObservation(rep.ID, step.date, step.count)
		if err != nil {
			t.Fatalf("第 %d 条递增记录（%d）应被接受: %v", i+1, step.count, err)
		}
		if got := updated.Observations[len(updated.Observations)-1].GerminatedCount; got != step.count {
			t.Fatalf("第 %d 条记录萌发数 = %d, want %d", i+1, got, step.count)
		}
	}

	// 满额萌发后，仍禁止超过投放数（101）
	if _, err := svc.AddObservation(rep.ID, d4, 101); err == nil {
		t.Fatal("满额萌发后，超过投放数的记录应被拒绝，但没有错误")
	}
}

func TestFinishReplicate_RejectObservationAfterFinish(t *testing.T) {
	svc := newTestService(t)
	batch, _ := svc.CreateBatch("b", "s")
	rep, _ := svc.CreateReplicate(batch.ID, 100)

	_, err := svc.FinishReplicate(rep.ID)
	if err != nil {
		t.Fatal(err)
	}
	date := time.Date(2025, 5, 1, 0, 0, 0, 0, time.UTC)
	_, err = svc.AddObservation(rep.ID, date, 10)
	if err == nil {
		t.Fatal("期望结束后禁止观察错误，但没有错误")
	}
}

func TestBatchSummary(t *testing.T) {
	svc := newTestService(t)
	batch, _ := svc.CreateBatch("小麦", "小麦")
	rep1, _ := svc.CreateReplicate(batch.ID, 100)
	rep2, _ := svc.CreateReplicate(batch.ID, 200)

	// rep1 添加观察并结束
	date1 := time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC)
	svc.AddObservation(rep1.ID, date1, 80)
	svc.FinishReplicate(rep1.ID)

	// rep2 添加观察但未结束
	date2 := time.Date(2025, 6, 2, 0, 0, 0, 0, time.UTC)
	svc.AddObservation(rep2.ID, date2, 150)

	summary, err := svc.GetBatchSummary(batch.ID)
	if err != nil {
		t.Fatal(err)
	}
	if summary.FinishedReplicates != 1 {
		t.Errorf("FinishedReplicates = %d, want 1", summary.FinishedReplicates)
	}
	if summary.TotalSeedsPlanted != 100 {
		t.Errorf("TotalSeedsPlanted = %d, want 100", summary.TotalSeedsPlanted)
	}
	if summary.TotalGerminated != 80 {
		t.Errorf("TotalGerminated = %d, want 80", summary.TotalGerminated)
	}
	if summary.GerminationRate != 80.0 {
		t.Errorf("GerminationRate = %f, want 80.0", summary.GerminationRate)
	}
}
