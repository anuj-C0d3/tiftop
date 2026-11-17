package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

type Account struct {
	ent.Schema
}

func (Account) Fields() []ent.Field {
	return []ent.Field{
		field.String("owner_name"),
		field.String("first_line"),
		field.String("second_line"),
		field.String("city"),
		field.String("state"),
		field.String("country"),
		field.String("complete_address"),
		field.String("lt"),
		field.String("lg"),
	}
}

func (Account) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("owner", User.Type).
			Ref("accounts").
			Unique().
			Required(),
	}
}
