package models

import "time"

type Community struct {
	ID   int64  `json:"community_id" db:"community_id"`
	Name string `json:"community_name" db:"community_name"`
}
type CommunityDetail struct {
	ID   int64  `json:"community_id" db:"community_id"`
	Name string `json:"community_name" db:"community_name"`
	//omitempty如果该字段为空就不展示该字段
	Introduction string    `json:"introduction,omitempty" db:"introduction"`
	CreateTime   time.Time `json:"create_time" db:"create_time"`
}
