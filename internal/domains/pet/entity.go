package pet

import (
	"time"
)

type Status string

const (
	StatusAlive       Status = "ALIVE"
	StatusHungry      Status = "HUNGRY"
	StatusDirty       Status = "DIRTY"
	StatusSad         Status = "SAD"
	StatusWantsToSell Status = "WANTS_TO_SELL"
	StatusSleeping    Status = "SLEEPING"
	StatusDead        Status = "DEAD"
)

func (s Status) IsNeed() bool {
	switch s {
	case StatusHungry, StatusDirty, StatusSad, StatusWantsToSell:
		return true
	default:
		return false
	}
}

func AllNeedStatuses() []Status {
	return []Status{StatusHungry, StatusDirty, StatusSad, StatusWantsToSell}
}

type Hatergotchi struct {
	ID               int64
	UserID           int64
	Name             string
	Status           Status
	DateReg          time.Time
	DateDeath        *time.Time
	NextNeedAt       time.Time
	NeedDeadlineAt   *time.Time
	NeedWarningCount int
}

type PetWithTelegram struct {
	Pet        Hatergotchi
	TelegramID int64
}

type NeedDeadlineUpdate struct {
	TelegramID int64
	Warning    int
	Need       Status
	Dead       bool
}

type SleepUpdate struct {
	TelegramID int64
	PetName    string
	Need       Status
	Sleeping   bool
}

type CallbackState int

const (
	CallbackUnknown CallbackState = iota
	CallbackWrong
	CallbackCorrect
)
