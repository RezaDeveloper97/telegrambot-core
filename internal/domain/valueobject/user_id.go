package valueobject

import (
	"errors"
	"strconv"
)

type UserID struct {
	value int64
}

func NewUserID(id int64) (UserID, error) {
	if id <= 0 {
		return UserID{}, errors.New("user id must be positive")
	}
	return UserID{value: id}, nil
}

func (u UserID) Value() int64  { return u.value }
func (u UserID) String() string { return strconv.FormatInt(u.value, 10) }
