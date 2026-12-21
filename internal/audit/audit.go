// Package audit
package audit

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/auth"
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/database"
	"github.com/henrywhitaker3/ctxgen"
	"github.com/henrywhitaker3/windowframe/v2/uuid"
	"github.com/swaggest/jsonschema-go"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type Action string

const (
	CreateToken         Action = "Create Token"
	DeleteToken         Action = "Delete Token"
	RunTest             Action = "Run Test"
	BackfillWeather     Action = "Backfill Weather Data"
	RestoreResults      Action = "Restore Results"
	PurgeErrors         Action = "Purge Errors"
	DeletePastRetention Action = "Purge Expired Results"
)

func (a Action) JSONSchema() (jsonschema.Schema, error) {
	schema := jsonschema.Schema{}
	schema.AddType(jsonschema.String)
	schema.Enum = append(
		schema.Enum,
		string(CreateToken),
		string(DeleteToken),
		string(RunTest),
		string(BackfillWeather),
		string(RestoreResults),
		string(PurgeErrors),
		string(DeletePastRetention),
	)
	return schema, nil
}

type ActorType string

const (
	User   ActorType = "user"
	Token  ActorType = "token"
	System ActorType = "system"
)

func (a ActorType) JSONSchema() (jsonschema.Schema, error) {
	schema := jsonschema.Schema{}
	schema.AddType(jsonschema.String)
	schema.Enum = append(
		schema.Enum,
		string(User),
		string(Token),
		string(System),
	)
	return schema, nil
}

type Log struct {
	database.BaseModel
	// What happend
	Action    Action    `json:"action"`
	ActorType ActorType `json:"actor_type"`
	// Who performed the action - system, user id/email etc
	Actor *string `json:"actor"`
	// The item the action was performed on
	Target *datatypes.JSON `json:"target,omitempty"`
}

func (l Log) TableName() string {
	return "audit_logs"
}

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

type ListOpts struct {
	Page       int
	Limit      int
	Actions    []Action
	ActorTypes []ActorType
}

func (s *Service) List(ctx context.Context, opts ListOpts) (*database.Pagination[Log], error) {
	out := &database.Pagination[Log]{
		Page:  opts.Page,
		Limit: opts.Limit,
	}
	builder := gorm.G[Log](s.db).Scopes()
	if len(opts.Actions) > 0 {
		builder = builder.Where("action IN ?", opts.Actions)
	}
	if len(opts.ActorTypes) > 0 {
		builder = builder.Where("actor_type IN ?", opts.ActorTypes)
	}
	paginator, err := database.PaginateQuery(ctx, out, builder)
	if err != nil {
		return nil, fmt.Errorf("build audit logs paginator: %w", err)
	}

	results, err := builder.Scopes(paginator).Order("id DESC").Find(ctx)
	if err != nil {
		return nil, fmt.Errorf("list audit logs paginated: %w", err)
	}
	out.Data = results

	return out, nil
}

func (s *Service) Log(ctx context.Context, action Action) (Log, error) {
	actorType, actorDetail := actorDetails(ctx)
	log := Log{
		ID:        uuid.MustOrdered(),
		Action:    action,
		ActorType: actorType,
		Actor:     actorDetail,
	}
	if val := getTarget(ctx); val != nil {
		by, err := json.Marshal(val)
		if err == nil {
			log.Target = new(datatypes.JSON(by))
		}
	}

	if err := gorm.G[Log](s.db).Create(ctx, &log); err != nil {
		return Log{}, fmt.Errorf("store audit record: %w", err)
	}
	return log, nil
}

func actorDetails(ctx context.Context) (ActorType, *string) {
	actor, _ := ctxgen.ValueOk[string](ctx, "actor")
	var actorType ActorType
	var actorDetail *string
	switch actor {
	case "user":
		actorType = User
		sess, ok := ctxgen.ValueOk[auth.AuthenticateResult](ctx, "user")
		if ok {
			actorDetail = &sess.Email
		}
	case "token":
		actorType = Token
	default:
		actorType = System
	}
	return actorType, actorDetail
}

func Register(db *gorm.DB) error {
	return db.AutoMigrate(&Log{})
}
