package newsfeed

import (
	"context"
	"strconv"

	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

var errCommentNotFound = apperr.NotFound("Không tìm thấy bình luận")

func summarizeReactions(rows []*omap.Map, key, targetID, uid string) *omap.Map {
	counts := map[string]int{}
	total := 0
	var mine any
	for _, r := range rows {
		if jsval.Str(r.Val(key)) != targetID {
			continue
		}
		k := jsval.Str(r.Val("loai"))
		if !reactionKindSet[k] {
			continue
		}
		counts[k]++
		total++
		if uid != "" && jsval.Str(r.Val("tai_khoan_id")) == uid {
			mine = k
		}
	}
	cm := omap.New()
	for _, k := range reactionKinds {
		cm.Set(k, float64(counts[k]))
	}
	return omap.Of("total", float64(total), "counts", cm, "mine", mine)
}

func (s *Service) postReactionSummary(ctx context.Context, postID float64, uid string) (*omap.Map, error) {
	rows, err := s.repo.PostReactions(ctx, []float64{postID})
	if err != nil {
		return nil, err
	}
	return summarizeReactions(rows, "bai_viet_id", jsval.Str(postID), uid), nil
}

func (s *Service) commentReactionSummary(ctx context.Context, commentID float64, uid string) (*omap.Map, error) {
	rows, err := s.repo.CommentReactions(ctx, []float64{commentID})
	if err != nil {
		return nil, err
	}
	return summarizeReactions(rows, "binh_luan_id", jsval.Str(commentID), uid), nil
}

// SetPostReaction: đặt / đổi cảm xúc của người gọi trên bài đang xem được; 1 dòng / người / bài.
func (s *Service) SetPostReaction(ctx context.Context, a *actor.Actor, postID float64, kind string) (*omap.Map, error) {
	_, uid, err := s.allow(ctx, a, "view")
	if err != nil {
		return nil, err
	}
	post, err := s.repo.GetPost(ctx, postID, false)
	if err != nil {
		return nil, err
	}
	ok, err := s.visiblePost(ctx, post, uid)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errNotFound
	}
	now := s.nowISO()
	err = s.tx(ctx, func(ctx context.Context) error {
		if err := s.repo.SetPostReaction(ctx, postID, uid, kind, now); err != nil {
			return err
		}
		if author := jsval.Str(post.Val("nguoi_tao_id")); author != "" && author != uid {
			key := "reaction:post:" + strconv.FormatInt(int64(postID), 10) + ":" + uid
			return s.enqueueNotificationTx(ctx, key, author, "nf_reaction", "Có cảm xúc mới",
				"Một thành viên đã bày tỏ cảm xúc về bài viết của bạn", postRef(postID), now)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.afterMutationNotify(ctx)
	sum, err := s.postReactionSummary(ctx, postID, uid)
	if err != nil {
		return nil, err
	}
	return omap.Of("reactions", sum), nil
}

func (s *Service) RemovePostReaction(ctx context.Context, a *actor.Actor, postID float64) (*omap.Map, error) {
	_, uid, err := s.allow(ctx, a, "view")
	if err != nil {
		return nil, err
	}
	post, err := s.repo.GetPost(ctx, postID, false)
	if err != nil {
		return nil, err
	}
	ok, err := s.visiblePost(ctx, post, uid)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errNotFound
	}
	if err := s.repo.RemovePostReaction(ctx, postID, uid); err != nil {
		return nil, err
	}
	sum, err := s.postReactionSummary(ctx, postID, uid)
	if err != nil {
		return nil, err
	}
	return omap.Of("reactions", sum), nil
}

// commentVisible: bình luận tồn tại, bài cha được xem; activeOnly = không cho thao tác cảm xúc lên tombstone.
func (s *Service) commentVisible(ctx context.Context, commentID float64, uid string, activeOnly bool) (*omap.Map, error) {
	c, err := s.repo.GetComment(ctx, commentID, false)
	if err != nil {
		return nil, err
	}
	if c == nil {
		return nil, errCommentNotFound
	}
	if activeOnly && jsval.Str(c.Val("trang_thai")) != "active" {
		return nil, errCommentNotFound
	}
	post, err := s.repo.GetPost(ctx, jsval.ToNumber(c.Val("bai_viet_id")), false)
	if err != nil {
		return nil, err
	}
	ok, err := s.visiblePost(ctx, post, uid)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errCommentNotFound
	}
	return c, nil
}

func (s *Service) SetCommentReaction(ctx context.Context, a *actor.Actor, commentID float64, kind string) (*omap.Map, error) {
	_, uid, err := s.allow(ctx, a, "view")
	if err != nil {
		return nil, err
	}
	c, err := s.commentVisible(ctx, commentID, uid, true)
	if err != nil {
		return nil, err
	}
	now := s.nowISO()
	err = s.tx(ctx, func(ctx context.Context) error {
		if err := s.repo.SetCommentReaction(ctx, commentID, uid, kind, now); err != nil {
			return err
		}
		if author := jsval.Str(c.Val("nguoi_tao_id")); author != "" && author != uid {
			key := "reaction:comment:" + strconv.FormatInt(int64(commentID), 10) + ":" + uid
			return s.enqueueNotificationTx(ctx, key, author, "nf_reaction", "Có cảm xúc mới",
				"Một thành viên đã bày tỏ cảm xúc về bình luận của bạn", commentRef(jsval.ToNumber(c.Val("bai_viet_id")), commentID), now)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.afterMutationNotify(ctx)
	sum, err := s.commentReactionSummary(ctx, commentID, uid)
	if err != nil {
		return nil, err
	}
	return omap.Of("reactions", sum), nil
}

func (s *Service) RemoveCommentReaction(ctx context.Context, a *actor.Actor, commentID float64) (*omap.Map, error) {
	_, uid, err := s.allow(ctx, a, "view")
	if err != nil {
		return nil, err
	}
	if _, err := s.commentVisible(ctx, commentID, uid, false); err != nil {
		return nil, err
	}
	if err := s.repo.RemoveCommentReaction(ctx, commentID, uid); err != nil {
		return nil, err
	}
	sum, err := s.commentReactionSummary(ctx, commentID, uid)
	if err != nil {
		return nil, err
	}
	return omap.Of("reactions", sum), nil
}
