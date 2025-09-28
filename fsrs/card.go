package fsrs

import (
	"time"
)

// State represents the learning state of a card
type State int

const (
	StateLearning State = iota + 1
	StateReview
	StateRelearning
)

// String returns the string representation of State
func (s State) String() string {
	switch s {
	case StateLearning:
		return "Learning"
	case StateReview:
		return "Review"
	case StateRelearning:
		return "Relearning"
	default:
		return "Unknown"
	}
}

// Rating represents the rating given during a card review
type Rating int

const (
	RatingAgain Rating = iota + 1
	RatingHard
	RatingGood
	RatingEasy
)

// String returns the string representation of Rating
func (r Rating) String() string {
	switch r {
	case RatingAgain:
		return "Again"
	case RatingHard:
		return "Hard"
	case RatingGood:
		return "Good"
	case RatingEasy:
		return "Easy"
	default:
		return "Unknown"
	}
}

// Card represents a flashcard in the FSRS system
type Card struct {
	CardID     int64     // Unique identifier for the card
	State      State     // Current learning state
	Step       int       // Current learning/relearning step (nil for Review state)
	Stability  float64   // Core mathematical parameter for scheduling
	Difficulty float64   // Core mathematical parameter for scheduling
	Due        time.Time // When the card is due next
	LastReview time.Time // When the card was last reviewed
}

// NewCard creates a new card with default values
func NewCard() *Card {
	now := time.Now().UTC()
	return &Card{
		CardID:     now.UnixMilli(),
		State:      StateLearning,
		Step:       0,
		Stability:  0,
		Difficulty: 0,
		Due:        now,
		LastReview: time.Time{}, // Zero value for "never reviewed"
	}
}

// NewCardWithID creates a new card with a specific ID
func NewCardWithID(cardID int64) *Card {
	card := NewCard()
	card.CardID = cardID
	return card
}

// CardDict represents the JSON-serializable form of a Card
type CardDict struct {
	CardID     int64   `json:"card_id"`
	State      int     `json:"state"`
	Step       *int    `json:"step"`
	Stability  *float64 `json:"stability"`
	Difficulty *float64 `json:"difficulty"`
	Due        string  `json:"due"`
	LastReview *string `json:"last_review"`
}

// ToDict converts a Card to a JSON-serializable dictionary
func (c *Card) ToDict() *CardDict {
	dict := &CardDict{
		CardID:     c.CardID,
		State:      int(c.State),
		Due:        c.Due.UTC().Format(time.RFC3339Nano),
	}

	if c.State == StateReview {
		dict.Step = nil
	} else {
		step := c.Step
		dict.Step = &step
	}

	if c.Stability != 0 {
		dict.Stability = &c.Stability
	}

	if c.Difficulty != 0 {
		dict.Difficulty = &c.Difficulty
	}

	if !c.LastReview.IsZero() {
		lastReview := c.LastReview.UTC().Format(time.RFC3339Nano)
		dict.LastReview = &lastReview
	}

	return dict
}

// FromDict creates a Card from a CardDict
func (c *Card) FromDict(dict *CardDict) error {
	c.CardID = dict.CardID
	c.State = State(dict.State)

	if dict.Step != nil {
		c.Step = *dict.Step
	}

	if dict.Stability != nil {
		c.Stability = *dict.Stability
	}

	if dict.Difficulty != nil {
		c.Difficulty = *dict.Difficulty
	}

	dueTime, err := time.Parse(time.RFC3339Nano, dict.Due)
	if err != nil {
		return err
	}
	c.Due = dueTime.UTC()

	if dict.LastReview != nil {
		lastReviewTime, err := time.Parse(time.RFC3339Nano, *dict.LastReview)
		if err != nil {
			return err
		}
		c.LastReview = lastReviewTime.UTC()
	}

	return nil
}