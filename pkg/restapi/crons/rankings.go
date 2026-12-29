package crons

import (
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
	"tx55/pkg/metalgearonline1/models"
	"tx55/pkg/metalgearonline1/types"
)

var l = logrus.WithField("pkg", "crons")

func ClearWeeklyStats(db *gorm.DB) {
	// Before we clear weekly, we need to update ranks and then award the champion
	UpdateRankings(db)
	AwardChampion(db)

	updates := map[string]interface{}{
		"kills":                0,
		"deaths":               0,
		"stuns":                0,
		"stuns_received":       0,
		"snake_frags":          0,
		"points":               0,
		"suicides":             0,
		"self_stuns":           0,
		"team_kills":           0,
		"team_stuns":           0,
		"rounds_played":        0,
		"rounds_no_death":      0,
		"kerotans_for_win":     0,
		"kerotans_placed":      0,
		"radio_uses":           0,
		"text_chat_uses":       0,
		"cqc_attacks":          0,
		"cqc_attacks_received": 0,
		"head_shots":           0,
		"head_shots_received":  0,
		"team_wins":            0,
		"kills_with_scorpion":  0,
		"kills_with_knife":     0,
		"times_eaten":          0,
		"rolls":                0,
		"infrared_goggle_uses": 0,
		"play_time":            0,
	}
	tx := db.Model(&models.PlayerStats{}).Where("period = ?", types.PeriodWeekly).Updates(updates)
	if tx.Error != nil {
		l.WithError(tx.Error).Error("failed to clear weekly stats")
	}
}

func AwardChampion(db *gorm.DB) {
	emblemText := "Champion"

	// UpdateColumns leaves updated_at alone, the game reads it as the last login

	// Find and clear the old chamption
	var oldChampion, newChampion models.User
	if err := db.Model(&models.User{}).Where("emblem_text = ?", emblemText).First(&oldChampion).Error; err != nil {
		l.WithError(err).Error("failed to find oldChampion")
	} else if err := db.Model(&models.User{}).Where("emblem_text = ?", emblemText).UpdateColumns(map[string]interface{}{
		"has_emblem":  false,
		"emblem_text": "",
	}).Error; err != nil {
		l.WithError(err).Error("failed to clear the old champion")
	}

	// Now find the new champion, but don't give it to the same user who had it last week
	if err := db.Model(&models.User{}).Order("weekly_rank asc").Where("weekly_rank > 0 AND id != ? AND NOT has_emblem", oldChampion.ID).First(&newChampion).Error; err != nil {
		l.WithError(err).Error("failed to find a new champion")
		return
	}
	db.Model(&newChampion).UpdateColumns(map[string]interface{}{
		"has_emblem":  true,
		"emblem_text": emblemText,
	})
}

//goland:noinspection Annotator,Annotator,Annotator,Annotator,Annotator,Annotator,Annotator,Annotator
func UpdateRankings(db *gorm.DB) {
	// The innerQuery is the key query. It queries for every user and generates their rank for each period/mode
	// The selector takes that query down to a single result that is good for the update query

	// Update the player_stats rank entries. These are stored with each period/mode/map entry. But as ranks in-game are
	// only shown on a per period/mode basis that is all we update to reflect
	innerQuery := "SELECT user_id, mode, period, rank() OVER (PARTITION BY mode, period ORDER BY SUM(points) DESC) AS `rank` FROM player_stats GROUP BY user_id, mode, period"
	selectorQuery := "SELECT `rank` from (" + innerQuery + ") as t WHERE t.user_id=player_stats.user_id AND t.mode=player_stats.mode AND t.period=player_stats.period"
	updateQuery := "UPDATE player_stats SET `rank` = (" + selectorQuery + ")"
	if tx := db.Exec(updateQuery); tx.Error != nil {
		l.WithError(tx.Error).Error("failed to update rankings")
	}

	// Update the Overall period(0) ranks in the users table
	innerQuery = "SELECT user_id, period, rank() OVER (PARTITION BY period ORDER BY SUM(points) DESC) AS `rank` FROM player_stats GROUP BY user_id, period"
	selectorQuery = "SELECT `rank` from (" + innerQuery + ") as t WHERE t.user_id=users.id AND t.period=0"
	updateQuery = "UPDATE users SET overall_rank = (" + selectorQuery + ")"
	if tx := db.Exec(updateQuery); tx.Error != nil {
		l.WithError(tx.Error).Error("failed to update overall rankings")
	}

	// Update the Weekly period(1) ranks in the users table
	selectorQuery = "SELECT `rank` from (" + innerQuery + ") as t WHERE t.user_id=users.id AND t.period=1"
	updateQuery = "UPDATE users SET weekly_rank = (" + selectorQuery + ")"
	if tx := db.Exec(updateQuery); tx.Error != nil {
		l.WithError(tx.Error).Error("failed to update weekly rankings")
	}

	// rank() users by users.vs_rating, and store the result in users.vs_rating_rank
	innerQuery = "SELECT id, rank() OVER (ORDER BY vs_rating DESC) AS `rank` FROM users"
	selectorQuery = "SELECT `rank` from (" + innerQuery + ") as t WHERE t.id=users.id"
	updateQuery = "UPDATE users SET vs_rating_rank = (" + selectorQuery + ")"
	if tx := db.Exec(updateQuery); tx.Error != nil {
		l.WithError(tx.Error).Error("failed to update vs rating rankings")
	}

}
