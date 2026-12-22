package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"hatergotchi/internal/domains/pet"
)

func TestRandomPetName(t *testing.T) {
	if len(petNames) != 25 {
		t.Fatalf("expected 25 names, got %d", len(petNames))
	}

	selected := randomPetName()
	for _, name := range petNames {
		if selected == name {
			return
		}
	}
	t.Fatalf("selected name %q is not in the list", selected)
}

func TestRandomNeedCanSelectEveryNeedStatus(t *testing.T) {
	statuses := pet.AllNeedStatuses()
	for index, want := range statuses {
		got := randomNeedWith(func(limit int) int {
			if limit != len(statuses) {
				t.Fatalf("random selection limit = %d, want %d", limit, len(statuses))
			}
			return index
		})
		if got != want {
			t.Errorf("selection at index %d = %q, want %q", index, got, want)
		}
	}
}

func TestIsSleepingHoursUsesMoscowTime(t *testing.T) {
	tests := []struct {
		name string
		time time.Time
		want bool
	}{
		{name: "before bedtime", time: time.Date(2026, 12, 22, 18, 59, 0, 0, time.UTC), want: false},
		{name: "bedtime", time: time.Date(2026, 12, 22, 19, 0, 0, 0, time.UTC), want: true},
		{name: "before waking", time: time.Date(2026, 12, 23, 4, 59, 0, 0, time.UTC), want: true},
		{name: "waking time", time: time.Date(2026, 12, 23, 5, 0, 0, 0, time.UTC), want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isSleepingHours(tt.time); got != tt.want {
				t.Fatalf("isSleepingHours(%s) = %t, want %t", tt.time, got, tt.want)
			}
		})
	}
}

func TestClaimDueNeedsAppliesNeedAndDeadline(t *testing.T) {
	now := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
	repository := &petRepositoryFake{pets: []pet.PetWithTelegram{{
		Pet:        pet.Hatergotchi{ID: 1, Status: pet.StatusAlive, NextNeedAt: now.Add(-time.Second)},
		TelegramID: 42,
	}}}

	got, err := NewPetService(repository, time.Hour).ClaimDueNeeds(context.Background(), now, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d due pets, want 1", len(got))
	}
	if !got[0].Pet.Status.IsNeed() {
		t.Fatalf("status = %q, want a need status", got[0].Pet.Status)
	}
	if want := now.Add(needDeadlineInterval); got[0].Pet.NeedDeadlineAt == nil || !got[0].Pet.NeedDeadlineAt.Equal(want) {
		t.Fatalf("need deadline = %v, want %v", got[0].Pet.NeedDeadlineAt, want)
	}
	if got[0].Pet.NeedWarningCount != 0 {
		t.Fatalf("warning count = %d, want 0", got[0].Pet.NeedWarningCount)
	}
}

func TestInspectCallbackAllowsAvitoGiftWithoutResolvingOtherNeeds(t *testing.T) {
	tests := []struct {
		name         string
		currentNeed  pet.Status
		expectedNeed pet.Status
		action       pet.Status
		want         pet.CallbackState
	}{
		{name: "gift while hungry", currentNeed: pet.StatusHungry, expectedNeed: pet.StatusHungry, action: pet.StatusSad, want: pet.CallbackCorrect},
		{name: "gift while sad", currentNeed: pet.StatusSad, expectedNeed: pet.StatusSad, action: pet.StatusSad, want: pet.CallbackCorrect},
		{name: "gift without a need from stale keyboard", currentNeed: pet.StatusAlive, expectedNeed: pet.StatusHungry, action: pet.StatusSad, want: pet.CallbackCorrect},
		{name: "wrong care action", currentNeed: pet.StatusHungry, expectedNeed: pet.StatusHungry, action: pet.StatusDirty, want: pet.CallbackWrong},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repository := &petRepositoryFake{pets: []pet.PetWithTelegram{{
				Pet:        pet.Hatergotchi{ID: 1, Status: tt.currentNeed},
				TelegramID: 42,
			}}}
			service := NewPetService(repository, time.Hour)
			state, _, err := service.InspectCallback(context.Background(), 42, tt.expectedNeed, tt.action)
			if err != nil {
				t.Fatal(err)
			}
			if state != tt.want {
				t.Fatalf("callback state = %v, want %v", state, tt.want)
			}
		})
	}
}

func TestProcessNeedDeadlinesWarnsThenKills(t *testing.T) {
	now := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
	deadline := now.Add(-time.Second)
	repository := &petRepositoryFake{pets: []pet.PetWithTelegram{{
		Pet: pet.Hatergotchi{
			ID:               1,
			Status:           pet.StatusHungry,
			NeedDeadlineAt:   &deadline,
			NeedWarningCount: 0,
		},
		TelegramID: 42,
	}}}
	service := NewPetService(repository, time.Hour)

	warnings, err := service.ProcessNeedDeadlines(context.Background(), now, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(warnings) != 1 || warnings[0].Warning != 1 || warnings[0].Dead || warnings[0].Need != pet.StatusHungry {
		t.Fatalf("first deadline result = %+v, want one warning", warnings)
	}
	current := repository.pets[0].Pet
	if current.NeedWarningCount != 1 || current.NeedDeadlineAt == nil || !current.NeedDeadlineAt.Equal(now.Add(needDeadlineInterval)) {
		t.Fatalf("pet after warning = %+v", current)
	}

	nextNow := now.Add(needDeadlineInterval)
	deadline = nextNow
	repository.pets[0].Pet.NeedDeadlineAt = &deadline
	deaths, err := service.ProcessNeedDeadlines(context.Background(), nextNow, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(deaths) != 1 || !deaths[0].Dead {
		t.Fatalf("second deadline result = %+v, want death", deaths)
	}
	current = repository.pets[0].Pet
	if current.Status != pet.StatusDead || current.NeedDeadlineAt != nil || current.NeedWarningCount != 0 {
		t.Fatalf("pet after death = %+v", current)
	}
}

func TestProcessSleepScheduleTransitionsAndWakes(t *testing.T) {
	repository := &petRepositoryFake{pets: []pet.PetWithTelegram{{
		Pet:        pet.Hatergotchi{ID: 1, Name: "Питомец", Status: pet.StatusAlive},
		TelegramID: 42,
	}}}
	service := NewPetService(repository, time.Hour)

	bedtime := time.Date(2026, 12, 22, 19, 0, 0, 0, time.UTC)
	asleep, err := service.ProcessSleepSchedule(context.Background(), bedtime)
	if err != nil {
		t.Fatal(err)
	}
	if len(asleep) != 1 || !asleep[0].Sleeping || repository.pets[0].Pet.Status != pet.StatusSleeping {
		t.Fatalf("sleep transition = %+v, pet = %+v", asleep, repository.pets[0].Pet)
	}

	wakeTime := time.Date(2026, 12, 23, 5, 0, 0, 0, time.UTC)
	awake, err := service.ProcessSleepSchedule(context.Background(), wakeTime)
	if err != nil {
		t.Fatal(err)
	}
	if len(awake) != 1 || awake[0].Sleeping || !awake[0].Need.IsNeed() || repository.pets[0].Pet.Status != awake[0].Need {
		t.Fatalf("wake transition = %+v, pet = %+v", awake, repository.pets[0].Pet)
	}
}

type petRepositoryFake struct {
	pets []pet.PetWithTelegram
}

func (r *petRepositoryFake) GetActive(context.Context, int64) (*pet.Hatergotchi, error) {
	return nil, nil
}

func (r *petRepositoryFake) GetActiveByTelegramID(_ context.Context, telegramID int64) (*pet.Hatergotchi, error) {
	for _, item := range r.pets {
		if item.TelegramID == telegramID {
			return &item.Pet, nil
		}
	}
	return nil, nil
}

func (r *petRepositoryFake) Create(_ context.Context, p *pet.Hatergotchi) (*pet.Hatergotchi, error) {
	return p, nil
}

func (r *petRepositoryFake) GetDueByNextNeedAt(_ context.Context, status pet.Status, before time.Time, limit int) ([]pet.PetWithTelegram, error) {
	result := make([]pet.PetWithTelegram, 0)
	for _, item := range r.pets {
		if item.Pet.Status == status && !item.Pet.NextNeedAt.After(before) && len(result) < limit {
			result = append(result, item)
		}
	}
	return result, nil
}

func (r *petRepositoryFake) GetDueByNeedDeadline(_ context.Context, statuses []pet.Status, before time.Time) ([]pet.PetWithTelegram, error) {
	result := make([]pet.PetWithTelegram, 0)
	for _, item := range r.pets {
		if item.Pet.NeedDeadlineAt != nil && !item.Pet.NeedDeadlineAt.After(before) && hasStatus(statuses, item.Pet.Status) {
			result = append(result, item)
		}
	}
	return result, nil
}

func (r *petRepositoryFake) GetByStatuses(_ context.Context, statuses []pet.Status) ([]pet.PetWithTelegram, error) {
	result := make([]pet.PetWithTelegram, 0)
	for _, item := range r.pets {
		if hasStatus(statuses, item.Pet.Status) {
			result = append(result, item)
		}
	}
	return result, nil
}

func (r *petRepositoryFake) Update(_ context.Context, p *pet.Hatergotchi) error {
	for i := range r.pets {
		if r.pets[i].Pet.ID == p.ID {
			r.pets[i].Pet = *p
			return nil
		}
	}
	return errors.New("pet not found")
}

func (r *petRepositoryFake) UpdateIfStatus(_ context.Context, p *pet.Hatergotchi, expectedStatus pet.Status) (bool, error) {
	for i := range r.pets {
		if r.pets[i].Pet.ID == p.ID && r.pets[i].Pet.Status == expectedStatus {
			r.pets[i].Pet = *p
			return true, nil
		}
	}
	return false, nil
}

func hasStatus(statuses []pet.Status, status pet.Status) bool {
	for _, candidate := range statuses {
		if candidate == status {
			return true
		}
	}
	return false
}
