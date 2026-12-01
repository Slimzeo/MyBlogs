package service

import (
	"errors"

	"myblog/internal/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var ErrLikeArticleUnavailable = errors.New("article is unavailable for likes")

type ArticleLikeState struct {
	Count int64 `json:"count"`
	Liked bool  `json:"liked"`
}

func (s *Service) ArticleLikeState(cid int, visitorHash string) (ArticleLikeState, error) {
	return readArticleLikeState(s.db, cid, visitorHash)
}

func readArticleLikeState(db *gorm.DB, cid int, visitorHash string) (ArticleLikeState, error) {
	var state ArticleLikeState
	result := db.Table("t_contents AS article").
		Select("COUNT(likes.cid) AS count, COALESCE(MAX(CASE WHEN likes.visitor_hash = ? THEN 1 ELSE 0 END), 0) AS liked", visitorHash).
		Joins("LEFT JOIN t_article_likes AS likes ON likes.cid = article.cid").
		Where("article.cid = ? AND article.type = ? AND article.status = ?", cid, model.TypeArticle, model.TypePublish).
		Group("article.cid").Scan(&state)
	if result.Error != nil {
		return state, result.Error
	}
	if result.RowsAffected == 0 {
		return state, ErrLikeArticleUnavailable
	}
	return state, nil
}

func (s *Service) SetArticleLike(cid int, visitorHash string, liked bool) (ArticleLikeState, error) {
	var state ArticleLikeState
	err := s.db.Transaction(func(tx *gorm.DB) error {
		// Start with a write so concurrent SQLite transactions don't have to
		// upgrade a read snapshot. The state query below checks publication
		// before commit and rolls back the write if the article is unavailable.
		if liked {
			like := model.ArticleLike{Cid: cid, VisitorHash: visitorHash}
			if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&like).Error; err != nil {
				return err
			}
		} else if err := tx.Where("cid = ? AND visitor_hash = ?", cid, visitorHash).Delete(&model.ArticleLike{}).Error; err != nil {
			return err
		}
		var err error
		state, err = readArticleLikeState(tx, cid, visitorHash)
		return err
	})
	return state, err
}

func (s *Service) ArticleLikeCounts(articles []model.Content) (map[int]int64, error) {
	counts := make(map[int]int64, len(articles))
	if len(articles) == 0 {
		return counts, nil
	}
	ids := make([]int, 0, len(articles))
	for _, article := range articles {
		ids = append(ids, article.Cid)
		counts[article.Cid] = 0
	}
	var totals []struct {
		Cid   int
		Count int64
	}
	if err := s.db.Model(&model.ArticleLike{}).Select("cid, COUNT(*) AS count").
		Where("cid IN ?", ids).Group("cid").Scan(&totals).Error; err != nil {
		return nil, err
	}
	for _, total := range totals {
		counts[total.Cid] = total.Count
	}
	return counts, nil
}
