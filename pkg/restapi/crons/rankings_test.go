package crons

import (
	"testing"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"tx55/pkg/metalgearonline1/models"
)

func champions(t *testing.T, db *gorm.DB) []string {
	t.Helper()
	var users []models.User
	if err := db.Where("emblem_text = ?", "Champion").Find(&users).Error; err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, u := range users {
		if !u.HasEmblem {
			t.Errorf("%s has the text without the emblem", u.Username)
		}
		out = append(out, string(u.Username))
	}
	return out
}

func TestAwardChampion(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&models.User{}); err != nil {
		t.Fatal(err)
	}

	lastLogin := time.Now().AddDate(0, 0, -45).Truncate(time.Second)
	insert := "INSERT INTO users (username, display_name, weekly_rank, has_emblem, emblem_text, updated_at) VALUES (?, ?, ?, ?, ?, ?)"
	for _, u := range []struct {
		name   string
		rank   interface{}
		emblem bool
		text   string
	}{
		{"unranked", nil, false, ""},
		{"zero", 0, false, ""},
		{"third", 3, false, ""},
		{"second", 2, false, ""},
		{"first", 1, false, ""},
		{"staff", 1, true, "Staff"},
		{"stale1", 8, true, "Champion"},
		{"stale2", 9, true, "Champion"},
	} {
		if err := db.Exec(insert, u.name, u.name, u.rank, u.emblem, u.text, lastLogin).Error; err != nil {
			t.Fatal(err)
		}
	}

	for week, want := range []string{"first", "second", "first"} {
		AwardChampion(db)
		if got := champions(t, db); len(got) != 1 || got[0] != want {
			t.Errorf("week %d: champions %v, want only %s", week+1, got, want)
		}
	}

	var users []models.User
	db.Find(&users)
	for _, u := range users {
		if !u.UpdatedAt.Equal(lastLogin) {
			t.Errorf("%s: last login changed to %s", u.Username, u.UpdatedAt)
		}
	}

	var staff models.User
	db.First(&staff, "username = ?", "staff")
	if !staff.HasEmblem || string(staff.EmblemText) != "Staff" {
		t.Error("another emblem was changed")
	}
}
