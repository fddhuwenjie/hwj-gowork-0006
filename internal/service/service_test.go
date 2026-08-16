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

func TestListReplicatesByBatchDoesNotMixBatches(t *testing.T) {
	svc := newTestService(t)
	firstBatch, _ := svc.CreateBatch("第一批", "小麦")
	secondBatch, _ := svc.CreateBatch("第二批", "玉米")
	firstRep, _ := svc.CreateReplicate(firstBatch.ID, 100)
	if _, err := svc.CreateReplicate(secondBatch.ID, 200); err != nil {
		t.Fatal(err)
	}
	reps, err := svc.ListReplicatesByBatch(firstBatch.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(reps) != 1 || reps[0].ID != firstRep.ID {
		t.Fatalf("按批次查询混入其他批次: %+v", reps)
	}
}

// TestObservationsIsolatedAcrossBatches 复现并验证：按批次查询试验组时，
// 返回的观察记录只应属于本批次的试验组，不能混入其他批次的观察记录。
func TestObservationsIsolatedAcrossBatches(t *testing.T) {
	svc := newTestService(t)
	batchA, _ := svc.CreateBatch("批次A", "小麦")
	batchB, _ := svc.CreateBatch("批次B", "玉米")
	repA, _ := svc.CreateReplicate(batchA.ID, 100)
	repB, _ := svc.CreateReplicate(batchB.ID, 200)

	// 批次A观察80，批次B观察150（同一天，分属不同批次）
	date := time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC)
	if _, err := svc.AddObservation(repA.ID, date, 80); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AddObservation(repB.ID, date, 150); err != nil {
		t.Fatal(err)
	}

	repsA, err := svc.ListReplicatesByBatch(batchA.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(repsA) != 1 || repsA[0].ID != repA.ID {
		t.Fatalf("批次A试验组混入其他批次: %+v", repsA)
	}
	obs := repsA[0].Observations
	if len(obs) != 1 {
		t.Fatalf("批次A观察记录数量 = %d, want 1 (混入其他批次观察): %+v", len(obs), obs)
	}
	if obs[0].GerminatedCount != 80 {
		t.Errorf("批次A观察记录萌发数 = %d, want 80 (混入其他批次观察)", obs[0].GerminatedCount)
	}
}

// TestBatchSummaryIsolatedAcrossBatches 复现并验证：批次汇总只应统计本批次的试验组，
// 不能混入其他批次的种子数、萌发数和已结束试验组。
func TestBatchSummaryIsolatedAcrossBatches(t *testing.T) {
	svc := newTestService(t)
	batchA, _ := svc.CreateBatch("批次A", "小麦")
	batchB, _ := svc.CreateBatch("批次B", "玉米")
	repA, _ := svc.CreateReplicate(batchA.ID, 100)
	repB, _ := svc.CreateReplicate(batchB.ID, 200)

	// 批次A：100粒，萌发80，已结束
	svc.AddObservation(repA.ID, time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC), 80)
	svc.FinishReplicate(repA.ID)
	// 批次B：200粒，萌发150，已结束
	svc.AddObservation(repB.ID, time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC), 150)
	svc.FinishReplicate(repB.ID)

	sumA, err := svc.GetBatchSummary(batchA.ID)
	if err != nil {
		t.Fatal(err)
	}
	if sumA.TotalReplicates != 1 {
		t.Errorf("批次A TotalReplicates = %d, want 1 (汇总混入其他批次)", sumA.TotalReplicates)
	}
	if sumA.FinishedReplicates != 1 {
		t.Errorf("批次A FinishedReplicates = %d, want 1 (汇总混入其他批次)", sumA.FinishedReplicates)
	}
	if sumA.TotalSeedsPlanted != 100 {
		t.Errorf("批次A TotalSeedsPlanted = %d, want 100 (汇总混入其他批次)", sumA.TotalSeedsPlanted)
	}
	if sumA.TotalGerminated != 80 {
		t.Errorf("批次A TotalGerminated = %d, want 80 (汇总混入其他批次)", sumA.TotalGerminated)
	}
	if sumA.GerminationRate != 80.0 {
		t.Errorf("批次A GerminationRate = %f, want 80.0 (汇总混入其他批次)", sumA.GerminationRate)
	}

	// 批次B也应只统计自身数据
	sumB, err := svc.GetBatchSummary(batchB.ID)
	if err != nil {
		t.Fatal(err)
	}
	if sumB.TotalSeedsPlanted != 200 || sumB.TotalGerminated != 150 {
		t.Errorf("批次B汇总混入其他批次: seeds=%d germinated=%d, want 200/150",
			sumB.TotalSeedsPlanted, sumB.TotalGerminated)
	}
}
