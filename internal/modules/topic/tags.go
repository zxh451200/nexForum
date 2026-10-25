package topic

import (
	"context"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"nexforum--git/core/auth"
	"nexforum--git/core/database"
	"nexforum--git/core/response"
	"nexforum--git/pkg/idgen"
)

// maxTagsPerTopic 是规范约定的单主题标签上限。
const maxTagsPerTopic = 5

// TopicTag 对应表 topic_tag：主题与标签的多对多关联。
type TopicTag struct {
	database.TenantModel
	TopicID idgen.ID `gorm:"index;not null"`
	TagID   idgen.ID `gorm:"index;not null"`
}

func (TopicTag) TableName() string { return "topic_tag" }

// TagView 是主题关联标签的返回结构。
type TagView struct {
	ID    idgen.ID `json:"id"`
	Name  string   `json:"name"`
	Color string   `json:"color"`
}

func validateTagCount(n int) error {
	if n > maxTagsPerTopic {
		return badReq("每个主题最多 5 个标签")
	}
	return nil
}

// dedupeIDs 去重并丢弃 0。
func dedupeIDs(ids []idgen.ID) []idgen.ID {
	seen := make(map[idgen.ID]bool, len(ids))
	out := make([]idgen.ID, 0, len(ids))
	for _, id := range ids {
		if id == 0 || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out
}

// TopicTags 返回主题已关联的标签。
func (s *Service) TopicTags(ctx context.Context, topicID idgen.ID) ([]TagView, error) {
	var rows []TagView
	err := s.db.WithContext(ctx).Table("tag AS t").
		Select("t.id AS id, t.name AS name, t.color AS color").
		Joins("JOIN topic_tag tt ON tt.tag_id = t.id").
		Where("tt.topic_id = ?", int64(topicID)).
		Order("t.id ASC").Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	return rows, nil
}

// SetTopicTags 整体替换主题标签：仅作者本人或超管；上限 5；标签必须存在。
func (s *Service) SetTopicTags(ctx context.Context, topicID idgen.ID, tagIDs []idgen.ID, actor idgen.ID, super bool) error {
	t, err := s.get(ctx, topicID)
	if err != nil {
		return err
	}
	if !super && t.AuthorID != actor {
		return response.Forbidden("error.forbidden").WithMsg("只能修改自己主题的标签")
	}
	uniq := dedupeIDs(tagIDs)
	if err := validateTagCount(len(uniq)); err != nil {
		return err
	}
	if len(uniq) > 0 {
		var cnt int64
		if err := s.db.WithContext(ctx).Table("tag").
			Where("id IN ?", ids64(uniq)).Count(&cnt).Error; err != nil {
			return err
		}
		if int(cnt) != len(uniq) {
			return badReq("包含不存在的标签")
		}
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("topic_id = ?", int64(topicID)).Delete(&TopicTag{}).Error; err != nil {
			return err
		}
		for _, tagID := range uniq {
			row := TopicTag{TopicID: topicID, TagID: tagID}
			if err := tx.Create(&row).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// Tags GET /topics/:id/tags
func (h *Handler) Tags(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	list, err := h.svc.TopicTags(c.Request.Context(), id)
	respond(c, list, err)
}

// SetTags PUT /topics/:id/tags，请求体 {"tagIds": ["1","2"]}。
func (h *Handler) SetTags(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	var body struct {
		TagIDs []string `json:"tagIds" binding:"required"`
	}
	if !response.BindJSON(c, &body) {
		return
	}
	tagIDs, ok := parseIDs(body.TagIDs)
	if !ok {
		response.Fail(c, response.BadRequest("error.bad_request"))
		return
	}
	cl := auth.ClaimsFrom(c)
	if cl == nil {
		response.Fail(c, response.Unauthorized("error.unauthorized"))
		return
	}
	respond(c, nil, h.svc.SetTopicTags(c.Request.Context(), id, tagIDs, cl.UserID, cl.Super))
}
