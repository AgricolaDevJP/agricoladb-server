package schema

import (
	"entgo.io/contrib/entgql"
	"entgo.io/ent"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

type Revision struct {
	ent.Schema
}

func (Revision) Fields() []ent.Field {
	return []ent.Field{
		field.Int("id"),
		field.String("key").Immutable().NotEmpty().Unique(),
		field.String("name_ja").Optional().Comment("版名（日本語）"),
		field.String("name_en").Optional().Comment("版名（英語）"),
	}
}

func (Revision) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("cards", Card.Type).Annotations(entgql.RelayConnection()).Comment("カード"),
		edge.To("products", Product.Type).Comment("製品"),
		edge.To("decks", Deck.Type).Comment("デッキ"),
	}
}

func (Revision) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entgql.QueryField(),
		schema.Comment("版"),
	}
}
