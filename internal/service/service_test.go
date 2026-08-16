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

func TestBatchSummaryCountsFinishedAndRunningReplicates(t *testing.T) {
	svc := newTestService(t)
	batch, _ := svc.CreateBatch("小麦", "小麦")
	finished, _ := svc.CreateReplicate(batch.ID, 100)
	if _, err := svc.CreateReplicate(batch.ID, 200); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AddObservation(finished.ID, time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC), 80); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.FinishReplicate(finished.ID); err != nil {
		t.Fatal(err)
	}
	summary, err := svc.GetBatchSummary(batch.ID)
	if err != nil {
		t.Fatal(err)
	}
	if summary.TotalReplicates != 2 || summary.FinishedReplicates != 1 {
		t.Fatalf("总组数/已结束组数 = %d/%d, want 2/1", summary.TotalReplicates, summary.FinishedReplicates)
	}
}
