// Package audit
package audit

import (
	"context"
	"fmt"

	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/auth"
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/database"
	"github.com/henrywhitaker3/ctxgen"
	"github.com/henrywhitaker3/windowframe/v2/uuid"
	"github.com/swaggest/jsonschema-go"
	"gorm.io/gorm"
)

type Action string

const (
	CreateToken Action = "Create Token"
	DeleteToken Action = "Delete Token"
	RunTest     Action = "Run Test"
)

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
}

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

func (s *Service) Log(ctx context.Context, action Action) (Log, error) {
	actorType, actorDetail := actorDetails(ctx)
	log := Log{
		ID:        uuid.MustOrdered(),
		Action:    action,
		ActorType: actorType,
		Actor:     actorDetail,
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
