package user

import (
	"time"
)

type User struct {
	ID         int64
	Name       string
	TelegramID int64
	DateReg    time.Time
}
