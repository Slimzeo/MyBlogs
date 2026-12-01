package model

type ArticleLike struct {
	Cid         int    `gorm:"column:cid;primaryKey;autoIncrement:false"`
	VisitorHash string `gorm:"column:visitor_hash;size:64;primaryKey"`
}

func (ArticleLike) TableName() string { return "t_article_likes" }
