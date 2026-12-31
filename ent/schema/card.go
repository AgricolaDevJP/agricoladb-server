package schema

import (
	"entgo.io/contrib/entgql"
	"entgo.io/ent"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

type Card struct {
	ent.Schema
}

func (Card) Fields() []ent.Field {
	return []ent.Field{
		field.Int("id"),
		field.String("literal_id").MaxLen(32).NotEmpty().Immutable().Comment("URL向けのID"),
		field.Int("revision_id").Immutable(),
		field.String("printed_id").Optional().Nillable().Comment("カードに印刷されたID"),
		field.String("play_agricola_card_id").Optional().Nillable().Comment("http://playagricola.com/Agricola/Cards/index.php 上でのID"),
		field.Int("deck_id").Optional(),
		field.Int("card_type_id"),
		field.Int("card_special_color_id").Optional(),
		field.String("name_ja").Optional().Nillable().Comment("カード名（日本語）"),
		field.String("name_en").Optional().Nillable().Comment("カード名（英語）"),
		field.Int("min_players_number").Optional().Nillable().Comment("最小プレイ人数"),
		field.String("prerequisite").Optional().Nillable().Comment("前提条件"),
		field.String("cost").Optional().Nillable().Comment("コスト"),
		field.Text("description").Optional().Nillable().Comment("テキスト"),
		field.Text("note").Optional().Nillable().Comment("訳注"),
		field.Bool("is_official_ja").Comment("公式日本語版のテキストかどうか"),
		field.Int("victory_point").Optional().Nillable().Comment("得点"),
		field.String("special_victory_point").Optional().Nillable().Comment("特殊な得点表示"),
		field.Bool("has_arrow").Comment("矢印マークがついているか"),
		field.Bool("has_bonus_point_icon").Comment("ボーナス点マークがあるか"),
		field.Bool("has_negative_bonus_point_icon").Comment("負のボーナス点マークがあるか"),
		field.Bool("has_pan_icon").Comment("鍋マークがあるか"),
		field.Bool("has_bread_icon").Comment("パンマークがあるか"),
		field.Bool("has_farm_planner_icon"),
		field.Bool("has_actions_booster_icon"),
		field.Bool("has_points_provider_icon"),
		field.Bool("has_goods_provider_icon"),
		field.Bool("has_food_provider_icon"),
		field.Bool("has_crop_provider_icon"),
		field.Bool("has_building_resource_provider_icon"),
		field.Bool("has_livestock_provider_icon"),
		field.Bool("has_cut_peat_icon"),
		field.Bool("has_fell_trees_icon"),
		field.Bool("has_slash_and_burn_icon"),
		field.Bool("has_hiring_fare_icon"),
	}
}

func (Card) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("revision", Revision.Type).Ref("cards").Unique().Field("revision_id").Immutable().Required().Comment("版"),
		edge.From("products", Product.Type).Ref("cards").Comment("収録製品"),
		edge.From("deck", Deck.Type).Ref("cards").Unique().Field("deck_id").Comment("デッキ"),
		edge.From("card_type", CardType.Type).Ref("cards").Unique().Field("card_type_id").Required().Comment("カードの種類"),
		edge.From("card_special_color", CardSpecialColor.Type).Ref("cards").Unique().Field("card_special_color_id").Comment("特殊な色"),
		edge.To("children", Card.Type).
			StorageKey(edge.Table("card_ancestors"), edge.Columns("card_id", "child_id")).Comment("再録関係の子孫カード"),
		edge.From("ancestors", Card.Type).Ref("children").Comment("再録関係の先祖カード"),
	}
}

func (Card) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("revision_id", "literal_id").Unique(),
	}
}

func (Card) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entgql.RelayConnection(),
		entgql.QueryField(),
		schema.Comment("カード"),
	}
}
