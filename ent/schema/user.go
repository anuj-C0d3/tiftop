package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

type User struct {
	ent.Schema
}

func (User) Fields() []ent.Field {
	return []ent.Field{
		// 1. UUID Primary Key: Matches 'string id = 1' in your proto and prevents ID enumeration
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New).
			Immutable(),

		// 2. Align with Proto: Split 'name' into first_name and last_name, adding NotEmpty rules
		field.String("first_name").
			NotEmpty().
			MaxLen(100),
		field.String("last_name").
			NotEmpty().
			MaxLen(100),

		// 3. Email Constraints: Added NotEmpty and safe max lengths for DB indexing
		field.String("email").
			Unique().
			NotEmpty().
			MaxLen(255),

		// 4. Phone Constraints
		field.String("phone").
			NotEmpty().
			MaxLen(20),
		field.String("profile_picture_url").Optional().Nillable(),

		// 5. Enum Fixes: Fixed "COSTOMER" typo and changed "PARTNERS" to singular "PARTNER"
		field.Enum("role").
			Values("PARTNER", "ADMIN", "RIDER", "CUSTOMER").
			Default("CUSTOMER"),

		field.String("password_hash").
		Optional().
		Nillable().
		Sensitive(),

		field.String("google_id").
		Optional().
		Nillable().
		Unique(),

		field.Enum("auth_provider").
		Values("LOCAL", "GOOGLE").
		Default("LOCAL"),

		// 6. Timestamps (Consider moving these to an ent.Mixin for reusability)
		field.Time("created_at").
			Default(time.Now).
			Immutable(),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now),
	}
}

func (User) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("accounts", Account.Type),
	}
}