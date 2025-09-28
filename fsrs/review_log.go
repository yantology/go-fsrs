package fsrs

import (
	"time"
)

// ReviewLog represents a log entry for a card review
type ReviewLog struct {
	CardID         int64     `json:"card_id"`
	Rating         Rating    `json:"rating"`
	ReviewDatetime time.Time `json:"review_datetime"`
	ReviewDuration *int      `json:"review_duration,omitempty"` // Duration in milliseconds
}

// NewReviewLog creates a new review log
func NewReviewLog(cardID int64, rating Rating, reviewDatetime time.Time, reviewDuration *int) *ReviewLog {
	return &ReviewLog{
		CardID:         cardID,
		Rating:         rating,
		ReviewDatetime: reviewDatetime,
		ReviewDuration: reviewDuration,
	}
}

// ReviewLogDict represents the JSON-serializable form of a ReviewLog
type ReviewLogDict struct {
	CardID         int64  `json:"card_id"`
	Rating         int    `json:"rating"`
	ReviewDatetime string `json:"review_datetime"`
	ReviewDuration *int   `json:"review_duration,omitempty"`
}

// ToDict converts a ReviewLog to a JSON-serializable dictionary
func (rl *ReviewLog) ToDict() *ReviewLogDict {
	dict := &ReviewLogDict{
		CardID:         rl.CardID,
		Rating:         int(rl.Rating),
		ReviewDatetime: rl.ReviewDatetime.UTC().Format(time.RFC3339Nano),
		ReviewDuration: rl.ReviewDuration,
	}
	return dict
}

// FromDict creates a ReviewLog from a ReviewLogDict
func (rl *ReviewLog) FromDict(dict *ReviewLogDict) error {
	rl.CardID = dict.CardID
	rl.Rating = Rating(dict.Rating)

	reviewTime, err := time.Parse(time.RFC3339Nano, dict.ReviewDatetime)
	if err != nil {
		return err
	}
	rl.ReviewDatetime = reviewTime.UTC()

	rl.ReviewDuration = dict.ReviewDuration

	return nil
}