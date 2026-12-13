package data

import "time"

type Groups struct {
	ID         int64     `json:"id"`
	Name       string    `json:"group_name"`
	Created_by int32     `json:"created_by,omitempty"`
	Created_at time.Time `json:"created_at,omitempty"`
}

type GroupMembers struct {
	ID        int64     `json:"id"`
	Group_id  int64     `json:"group_id"`
	User_id   int64     `json:"user_id"`
	Role      string    `json:"role"`
	Joined_at time.Time `json:"joined_at"`
}
