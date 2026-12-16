// Copyright 2023 Heroic Labs & Contributors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package hiro

import (
	"context"
	"database/sql"

	"github.com/heroiclabs/nakama-common/runtime"
)

var (
	ErrEventLeaderboardsNotFound         = runtime.NewError("event leaderboard not found", 3)           // INVALID_ARGUMENT
	ErrEventLeaderboardsAlreadyClaimed   = runtime.NewError("event leaderboard already claimed", 3)     // INVALID_ARGUMENT
	ErrEventLeaderboardsNotComplete      = runtime.NewError("event leaderboard not complete", 3)        // INVALID_ARGUMENT
	ErrEventLeaderboardsNotActive        = runtime.NewError("event leaderboard not active", 3)          // INVALID_ARGUMENT
	ErrEventLeaderboardsNotJoined        = runtime.NewError("event leaderboard cohort not assigned", 9) // FAILED_PRECONDITION
	ErrEventLeaderboardsNotClaimed       = runtime.NewError("event leaderboard not claimed", 3)         // INVALID_ARGUMENT
	ErrEventLeaderboardsNotUpdatable     = runtime.NewError("event leaderboard not updatable", 3)       // INVALID_ARGUMENT
	ErrEventLeaderboardsNotClaimable     = runtime.NewError("event leaderboard not claimable", 3)       // INVALID_ARGUMENT
	ErrEventLeaderboardsRollWindowClosed = runtime.NewError("event leaderboard roll window closed", 3)  // INVALID_ARGUMENT
)

// EventLeaderboardsConfig is the data definition for the EventLeaderboardsSystem type.
type EventLeaderboardsConfig struct {
	EventLeaderboards map[string]*EventLeaderboardsConfigLeaderboard `json:"event_leaderboards,omitempty"`
}

type EventLeaderboardsConfigLeaderboard struct {
	Name                 string                                                     `json:"name,omitempty"`
	Description          string                                                     `json:"description,omitempty"`
	Category             string                                                     `json:"category,omitempty"`
	Ascending            bool                                                       `json:"ascending,omitempty"`
	Operator             string                                                     `json:"operator,omitempty"`
	ResetSchedule        string                                                     `json:"reset_schedule,omitempty"`
	CohortSize           int                                                        `json:"cohort_size,omitempty"`
	TierOverrides        map[string]*EventLeaderboardsConfigLeaderboardTierOverride `json:"tier_overrides,omitempty"`
	AdditionalProperties map[string]string                                          `json:"additional_properties,omitempty"`
	MaxNumScore          int                                                        `json:"max_num_score,omitempty"`
	RewardTiers          map[string][]*EventLeaderboardsConfigLeaderboardRewardTier `json:"reward_tiers,omitempty"`
	ChangeZones          map[string]*EventLeaderboardsConfigChangeZone              `json:"change_zones,omitempty"`
	Tiers                int                                                        `json:"tiers,omitempty"`
	MaxIdleTierDrop      int                                                        `json:"max_idle_tier_drop,omitempty"`
	StartTimeSec         int64                                                      `json:"start_time_sec,omitempty"`
	EndTimeSec           int64                                                      `json:"end_time_sec,omitempty"`
	Duration             int64                                                      `json:"duration,omitempty"`
	MaxRolls             int64                                                      `json:"max_rolls,omitempty"`
	RollDurationSec      int64                                                      `json:"roll_duration_sec,omitempty"`
	ScoreTarget          int64                                                      `json:"score_target,omitempty"`
	ScoreTargetPlayers   int64                                                      `json:"score_target_players,omitempty"`
	ScoreTimeLimitSec    int64                                                      `json:"score_time_limit_sec,omitempty"`
	TierDeltaPerPhase    int64                                                      `json:"tier_delta_per_phase,omitempty"`
	RollCooldownSec      int64                                                      `json:"roll_cooldown_sec,omitempty"`
	//TierChangeOnReroll   bool                                                       `json:"tier_change_on_reroll,omitempty"`

	BackingId           string `json:"-"`
	CalculatedBackingId string `json:"-"`
}

type EventLeaderboardsConfigLeaderboardTierOverride struct {
	Name               string `json:"name,omitempty"`
	Description        string `json:"description,omitempty"`
	CohortSize         int    `json:"cohort_size,omitempty"`
	MaxNumScore        int    `json:"max_num_score,omitempty"`
	ScoreTarget        int64  `json:"score_target,omitempty"`
	ScoreTargetPlayers int64  `json:"score_target_players,omitempty"`
	ScoreTimeLimitSec  int64  `json:"score_time_limit_sec,omitempty"`
	TierDeltaPerPhase  int64  `json:"tier_delta_per_phase,omitempty"`
}

type EventLeaderboardsConfigLeaderboardRewardTier struct {
	Name              string               `json:"name,omitempty"`
	RankMax           int                  `json:"rank_max,omitempty"`
	RankMin           int                  `json:"rank_min,omitempty"`
	Reward            *EconomyConfigReward `json:"reward,omitempty"`
	TierChange        int                  `json:"tier_change,omitempty"`
	RollCooldownSec   int64                `json:"roll_cooldown_sec,omitempty"`
	RerollCountFreeze bool                 `json:"reroll_count_freeze,omitempty"`
}

type EventLeaderboardsConfigChangeZone struct {
	Promotion                  float64 `json:"promotion,omitempty"`
	Demotion                   float64 `json:"demotion,omitempty"`
	DemoteIdle                 bool    `json:"demote_idle,omitempty"`
	UseMaxCohortSize           bool    `json:"use_max_cohort_size,omitempty"`
	PromotionRerollCountFreeze bool    `json:"promotion_reroll_count_freeze,omitempty"`
	DemotionRerollCountFreeze  bool    `json:"demotion_reroll_count_freeze,omitempty"`
	NochangeRerollCountFreeze  bool    `json:"nochange_reroll_count_freeze,omitempty"`
}

// An EventLeaderboardsSystem is a gameplay system which represents cohort-segmented, tier-based event leaderboards.
type EventLeaderboardsSystem interface {
	System

	// ListEventLeaderboard returns available event leaderboards for the user.
	ListEventLeaderboard(ctx context.Context, logger runtime.Logger, nk runtime.NakamaModule, userID string, withScores bool, categories []string) (eventLeaderboards []*EventLeaderboard, err error)

	// GetEventLeaderboard returns a specified event leaderboard's cohort for the user.
	GetEventLeaderboard(ctx context.Context, logger runtime.Logger, nk runtime.NakamaModule, userID, eventLeaderboardID string) (eventLeaderboard *EventLeaderboard, err error)

	// RollEventLeaderboard places the user into a new cohort for the specified event leaderboard if possible.
	RollEventLeaderboard(ctx context.Context, logger runtime.Logger, nk runtime.NakamaModule, userID, eventLeaderboardID string, tier *int, claimReward bool, matchmakerProperties map[string]interface{}, metadata map[string]interface{}) (eventLeaderboard *EventLeaderboard, err error)

	// UpdateEventLeaderboard updates the user's score in the specified event leaderboard, and returns the user's updated cohort information.
	UpdateEventLeaderboard(ctx context.Context, logger runtime.Logger, db *sql.DB, nk runtime.NakamaModule, userID, username, eventLeaderboardID string, score, subscore int64, metadata map[string]interface{}, conditionalMetadataUpdate bool) (eventLeaderboard *EventLeaderboard, err error)

	// ClaimEventLeaderboard claims the user's reward for the given event leaderboard.
	ClaimEventLeaderboard(ctx context.Context, logger runtime.Logger, nk runtime.NakamaModule, userID, eventLeaderboardID string) (eventLeaderboard *EventLeaderboard, err error)

	// SetOnEventLeaderboardsReward sets a custom reward function which will run after an event leaderboard's reward is rolled.
	SetOnEventLeaderboardsReward(fn OnReward[*EventLeaderboardsConfigLeaderboard])

	// SetOnEventLeaderboardCohortSelection sets a custom function that can replace the cohort or opponent selection feature of event leaderboards.
	SetOnEventLeaderboardCohortSelection(fn OnEventLeaderboardCohortSelection)

	// DebugFill fills the user's current cohort with dummy users for all remaining available slots.
	DebugFill(ctx context.Context, logger runtime.Logger, nk runtime.NakamaModule, userID, eventLeaderboardID string, targetCount int) (eventLeaderboard *EventLeaderboard, err error)

	// DebugRandomScores assigns random scores to the participants of the user's current cohort, except to the user themselves.
	DebugRandomScores(ctx context.Context, logger runtime.Logger, nk runtime.NakamaModule, userID, eventLeaderboardID string, scoreMin, scoreMax, subscoreMin, subscoreMax int64, operator *int) (eventLeaderboard *EventLeaderboard, err error)

	// DebugUnenroll removes the user from their current cohort in the specified event leaderboard.
	DebugUnenroll(ctx context.Context, logger runtime.Logger, nk runtime.NakamaModule, userID, eventLeaderboardID string) (eventLeaderboard *EventLeaderboard, err error)
}

type EventLeaderboardCohortConfig struct {
	// Force a new cohort even if cohort selection did not find an appropriate one.
	ForceNewCohort bool `json:"force_new_cohort,omitempty"`
	// Optionally use a specified tier instead of the expected one for the user.
	Tier *int `json:"tier,omitempty"`
}

type OnEventLeaderboardCohortSelection func(ctx context.Context, logger runtime.Logger, nk runtime.NakamaModule, storageIndex string, eventID string, config *EventLeaderboardsConfigLeaderboard, userID string, tier int, matchmakerProperties map[string]interface{}) (cohortID string, cohortUserIDs []string, newCohort *EventLeaderboardCohortConfig, err error)
