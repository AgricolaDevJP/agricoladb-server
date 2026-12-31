package schema

import (
	"entgo.io/contrib/entgql"
	"entgo.io/ent"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

type Product struct {
	ent.Schema
}

func (Product) Fields() []ent.Field {
	return []ent.Field{
		field.Int("id"),
		field.Int("revision_id").Immutable(),
		field.Bool("is_official_ja").Comment("公式日本語版製品があるか"),
		field.String("name_ja").Optional().Comment("製品名（日本語）"),
		field.String("name_en").Optional().Comment("製品名（英語）"),
		field.Int("published_year").Optional().Comment("発売年"),
	}
}

func (Product) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("cards", Card.Type).Annotations(entgql.RelayConnection()).Comment("カード"),
		edge.From("revision", Revision.Type).Ref("products").Unique().Field("revision_id").Immutable().Required().Comment("版"),
	}
}

func (Product) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entgql.QueryField(),
		schema.Comment("製品"),
	}
}
