package domain

import "time"

// Batch 种子批次。
type Batch struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	SeedType  string    `json:"seed_type"`
	CreatedAt time.Time `json:"created_at"`
}

// Replicate 重复试验组。
type Replicate struct {
	ID           string        `json:"id"`
	BatchID      string        `json:"batch_id"`
	SeedsPlant   int           `json:"seeds_planted"`
	CreatedAt    time.Time     `json:"created_at"`
	Finished     bool          `json:"finished"`
	FinishedAt   *time.Time    `json:"finished_at,omitempty"`
	Observations []Observation `json:"observations,omitempty"`
}

// Observation 观察记录。
type Observation struct {
	Date            time.Time `json:"date"`
	GerminatedCount int       `json:"germinated_count"`
}

// BatchSummary 批次汇总信息。
type BatchSummary struct {
	BatchID            string  `json:"batch_id"`
	BatchName          string  `json:"batch_name"`
	SeedType           string  `json:"seed_type"`
	TotalReplicates    int     `json:"total_replicates"`
	FinishedReplicates int     `json:"finished_replicates"`
	TotalSeedsPlanted  int     `json:"total_seeds_planted"`
	TotalGerminated    int     `json:"total_germinated"`
	GerminationRate    float64 `json:"germination_rate"` // 百分比
}
