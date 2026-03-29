package valueobject

import "errors"

type ChatID struct {
	value int64
}

func NewChatID(id int64) (ChatID, error) {
	if id == 0 {
		return ChatID{}, errors.New("chat id must not be zero")
	}
	return ChatID{value: id}, nil
}

func (c ChatID) Value() int64 { return c.value }
