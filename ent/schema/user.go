package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

type User struct {
	ent.Schema
}

func (User) Fields() []ent.Field {
	return []ent.Field{
		field.String("name"),
		field.String("email").Unique(),
		field.String("phone"),
		// field.Enum("role").Values("PARTNERS", "ADMIN", "RIDER", "COSTOMER").Default("COSTOMER"),
		// field.Enum("status").Values("DISABLED", "ENABLED").Default("ENABLED"),
		// field.Time("created_at").Default(time.Now).Immutable(),
		// field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now),
	}
}

func (User) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("accounts", Account.Type),
	}
}
