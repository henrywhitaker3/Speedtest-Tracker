// Package results
package results

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/database"
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/weather"
	"github.com/henrywhitaker3/windowframe/v2/tracing"
	"github.com/henrywhitaker3/windowframe/v2/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type Result struct {
	database.BaseModel

	Ping       *float64                             `json:"ping"`
	Download   *int64                               `json:"download"`
	Upload     *int64                               `json:"upload"`
	ServerID   *int                                 `json:"server_id"`
	ServerHost *string                              `json:"server_host"`
	ServerName *string                              `json:"server_name"`
	URL        *string                              `json:"url"`
	Error      *string                              `json:"error,omitempty"`
	Complete   bool                                 `json:"complete"          gorm:"index:idx_results_timeseries,expression:created_at,where:complete = true AND deleted_at IS NULL"`
	Raw        *datatypes.JSONType[SpeedtestOutput] `json:"raw"`
	Weather    *weather.Weather                     `json:"weather,omitempty" gorm:"foreignKey:ResultID;references:ID"`
}

type Repository struct {
	db *gorm.DB
}

func NewRepo(db *gorm.DB) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) Latest(ctx context.Context) (*Result, error) {
	result, err := gorm.G[Result](r.db).Preload("Weather", nil).Order("id DESC").First(ctx)
	return &result, err
}

func (r *Repository) Create(ctx context.Context) (*Result, error) {
	result := &Result{
		ID: uuid.MustOrdered(),
	}
	if err := gorm.G[Result](r.db).Create(ctx, result); err != nil {
		return nil, fmt.Errorf("store initial result: %w", err)
	}

	return result, nil
}

func (r *Repository) Fresh(ctx context.Context, result *Result) error {
	fresh, err := r.Get(ctx, result.ID)
	if err != nil {
		return err
	}
	*result = *fresh
	return nil
}

func (r *Repository) Get(ctx context.Context, id uuid.UUID) (*Result, error) {
	result, err := gorm.G[Result](r.db).Preload("Weather", nil).Where("id = ?", id).First(ctx)
	if err != nil {
		return nil, fmt.Errorf("get result: %w", err)
	}
	return &result, nil
}

func (r *Repository) Update(ctx context.Context, result *Result) error {
	if _, err := gorm.G[Result](r.db).
		Where("id = ?", result.ID).
		Select("*").
		Updates(ctx, *result); err != nil {
		return fmt.Errorf("store updated result: %w", err)
	}
	return nil
}

type ListOpts struct {
	Page  int
	Limit int
}

func (r *Repository) List(
	ctx context.Context,
	opts ListOpts,
) (*database.Pagination[Result], error) {
	out := &database.Pagination[Result]{
		Page:  opts.Page,
		Limit: opts.Limit,
	}
	paginator, err := database.Paginate(ctx, out, r.db)
	if err != nil {
		return nil, fmt.Errorf("build results paginator: %w", err)
	}

	results, err := gorm.G[Result](
		r.db,
	).Preload("Weather", nil).
		Scopes(paginator).
		Order("id DESC").
		Find(ctx)
	if err != nil {
		return nil, fmt.Errorf("list results paginated: %w", err)
	}
	out.Data = results

	return out, nil
}

type Stat struct {
	ID        uuid.UUID        `json:"id"`
	CreatedAt time.Time        `json:"created_at"`
	Ping      *float64         `json:"ping"`
	Download  *int64           `json:"download"`
	Upload    *int64           `json:"upload"`
	Weather   *weather.Weather `json:"weather,omitempty"`
}

func (r *Repository) Timeseries(ctx context.Context, period time.Duration) ([]Stat, error) {
	builder := gorm.G[Result](r.db).
		Select("id, ping, download, upload, created_at").
		Preload("Weather", nil)
	if period > 0 {
		now := time.Now()
		builder = builder.
			Where("created_at >= ?", now.Add(-period)).
			Where("created_at <= ?", now)
	}
	stats, err := builder.Where("complete = true").
		Order("created_at ASC").
		Find(ctx)
	if err != nil {
		return nil, fmt.Errorf("get result timeseries: %w", err)
	}

	out := []Stat{}
	for _, s := range stats {
		out = append(out, Stat{
			ID:        s.ID,
			CreatedAt: s.CreatedAt,
			Ping:      s.Ping,
			Download:  s.Download,
			Upload:    s.Upload,
			Weather:   s.Weather,
		})
	}

	return out, nil
}

// Forget permanently deletes results older than the given period
func (r *Repository) Forget(ctx context.Context, period time.Duration) (int, error) {
	cutoff := time.Now().Add(-period)
	var deleted int64
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		expired := tx.Unscoped().Model(&Result{}).Select("id").Where("created_at < ?", cutoff)
		if err := tx.Where("result_id IN (?)", expired).
			Delete(&weather.Weather{}).
			Error; err != nil {
			return err
		}
		result := tx.Unscoped().Where("created_at < ?", cutoff).Delete(&Result{})
		deleted = result.RowsAffected
		return result.Error
	})
	if err != nil {
		return 0, err
	}
	return int(deleted), nil
}

// PurgeErrors soft-deletes all results that have an error
func (r *Repository) PurgeErrors(ctx context.Context) error {
	if _, err := gorm.G[Result](r.db).Where("error IS NOT NULL").Delete(ctx); err != nil {
		return fmt.Errorf("purge errored results: %w", err)
	}
	return nil
}

func (r *Repository) Delete(ctx context.Context, id uuid.UUID) error {
	if _, err := gorm.G[Result](r.db).Where("id = ?", id).Delete(ctx); err != nil {
		return fmt.Errorf("delete result: %w", err)
	}
	return nil
}

const restoreBatchSize = 500

func (r *Repository) Restore(
	ctx context.Context,
	results []Result,
) (restored int, skipped int, err error) {
	db := r.db.WithContext(ctx).Begin()
	if db.Error != nil {
		return 0, 0, fmt.Errorf("begin restore transaction: %w", db.Error)
	}
	defer db.Rollback()

	seenCreatedAt, err := timesToSkip(ctx, db, results)
	if err != nil {
		return 0, 0, fmt.Errorf("get timestamps to filter out: %w", err)
	}

	for chunk := range slices.Chunk(results, restoreBatchSize) {
		toInsert := resultsToInsert(chunk, seenCreatedAt)

		skipped += len(chunk) - len(toInsert)

		if len(toInsert) == 0 {
			continue
		}

		if err := db.WithContext(ctx).CreateInBatches(&toInsert, len(toInsert)).Error; err != nil {
			return 0, 0, fmt.Errorf("store restored results: %w", err)
		}
		restored += len(toInsert)
	}

	if err := db.WithContext(ctx).Commit().Error; err != nil {
		return 0, 0, fmt.Errorf("commit restored results: %w", err)
	}

	return restored, skipped, nil
}

func timesToSkip(ctx context.Context, db *gorm.DB, all []Result) (map[int64]struct{}, error) {
	ctx, span := tracing.NewSpan(ctx, "Find existing timestamps")
	defer span.End()

	check := uniqueCreateAts(all)
	out := map[int64]struct{}{}

	for chunk := range slices.Chunk(check, 1000) {
		var existing []time.Time
		if err := db.WithContext(ctx).Unscoped().Model(&Result{}).
			Where("created_at IN ?", chunk).
			Pluck("created_at", &existing).Error; err != nil {
			return nil, fmt.Errorf("find restored result duplicates: %w", err)
		}
		for _, e := range existing {
			out[e.UTC().UnixNano()] = struct{}{}
		}
	}
	return out, nil
}

func resultsToInsert(
	chunk []Result,
	seenCreatedAt map[int64]struct{},
) []Result {
	out := make([]Result, 0, len(chunk))
	for _, r := range chunk {
		key := r.CreatedAt.UTC().UnixNano()
		if _, ok := seenCreatedAt[key]; ok {
			continue
		}
		seenCreatedAt[key] = struct{}{}
		out = append(out, r)
	}

	return out
}

func uniqueCreateAts(in []Result) []time.Time {
	seen := make(map[int64]struct{}, len(in))
	out := make([]time.Time, 0, len(in))
	for _, r := range in {
		key := r.CreatedAt.UTC().UnixNano()
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, r.CreatedAt)
	}
	return out
}

func Register(db *gorm.DB) error {
	return db.AutoMigrate(
		&Result{},
		&weather.Weather{},
	)
}
