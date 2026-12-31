package schema

import (
	"entgo.io/contrib/entgql"
	"entgo.io/ent"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

type CardSpecialColor struct {
	ent.Schema
}

func (CardSpecialColor) Fields() []ent.Field {
	return []ent.Field{
		field.Int("id"),
		field.String("key").Immutable().NotEmpty().Unique(),
		field.String("name_ja").Optional().Comment("色名（日本語）"),
		field.String("name_en").Optional().Comment("色名（英語）"),
	}
}

func (CardSpecialColor) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("cards", Card.Type).Annotations(entgql.RelayConnection()).Comment("カード"),
	}
}

func (CardSpecialColor) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entgql.QueryField(),
		schema.Comment("カードの特殊な色"),
	}
}
