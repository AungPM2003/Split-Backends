package data

import "time"

type Groups struct {
	ID           int64          `json:"id"`
	GroupName    string         `json:"group_name"`
	GroupMembers []GroupMembers `json:"group_members,omitempty"`
	CreatedBy    int64          `json:"created_by,omitempty"`
	CreatedAt    time.Time      `json:"created_at,omitempty"`
}

type GroupMembers struct {
	ID       int64     `json:"id"`
	GroupId  int64     `json:"group_id"`
	UserId   int64     `json:"user_id"`
	Role     string    `json:"role"`
	JoinedAt time.Time `json:"joined_at"`
}
