package schema

import (
	"entgo.io/contrib/entgql"
	"entgo.io/ent"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

type Deck struct {
	ent.Schema
}

func (Deck) Fields() []ent.Field {
	return []ent.Field{
		field.Int("id"),
		field.String("key").Immutable().NotEmpty().Unique(),
		field.Int("revision_id").Immutable(),
		field.String("name_ja").Optional().Comment("デッキ名（日本語）"),
		field.String("name_en").Optional().Comment("デッキ名（英語）"),
	}
}

func (Deck) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("cards", Card.Type).Annotations(entgql.RelayConnection()).Comment("カード"),
		edge.From("revision", Revision.Type).Ref("decks").Unique().Field("revision_id").Immutable().Required().Comment("版"),
	}
}

func (Deck) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entgql.QueryField(),
		schema.Comment("デッキ"),
	}
}
