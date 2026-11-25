package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
)

type RefreshToken struct {
	*ent.Schema
}

func (RefreshToken) Fields() []ent.Field{
	return []ent.Field{
		field.String("token_hash").Unique(),
		field.String("user_id"),
		field.Time("expires_at"),
		field.Bool("revoked").Default(false),
		field.Time("created_at").Default(time.Now).Immutable(),
	}
}