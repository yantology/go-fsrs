package tests

import (
	"testing"
	"time"

	"github.com/yantology/go-fsrs/fsrs"
)

func TestCardSerialization(t *testing.T) {
	// Create a card with all fields set
	now := time.Now().UTC()
	card := &fsrs.Card{
		CardID:     12345,
		State:      fsrs.StateReview,
		Step:       0,
		Stability:  5.5,
		Difficulty: 3.2,
		Due:        now.Add(24 * time.Hour),
		LastReview: now,
	}

	// Test ToDict
	dict := card.ToDict()
	if dict == nil {
		t.Fatal("ToDict() returned nil")
	}

	if dict.CardID != card.CardID {
		t.Errorf("Expected CardID %d, got %d", card.CardID, dict.CardID)
	}

	if dict.State != int(card.State) {
		t.Errorf("Expected State %d, got %d", card.State, dict.State)
	}

	if dict.Stability == nil || *dict.Stability != card.Stability {
		t.Errorf("Expected Stability %f, got %v", card.Stability, dict.Stability)
	}

	if dict.Difficulty == nil || *dict.Difficulty != card.Difficulty {
		t.Errorf("Expected Difficulty %f, got %v", card.Difficulty, dict.Difficulty)
	}

	// Test FromDict
	newCard := &fsrs.Card{}
	err := newCard.FromDict(dict)
	if err != nil {
		t.Fatalf("FromDict() failed: %v", err)
	}

	if newCard.CardID != card.CardID {
		t.Errorf("Expected CardID %d, got %d", card.CardID, newCard.CardID)
	}

	if newCard.State != card.State {
		t.Errorf("Expected State %v, got %v", card.State, newCard.State)
	}

	if newCard.Stability != card.Stability {
		t.Errorf("Expected Stability %f, got %f", card.Stability, newCard.Stability)
	}

	if newCard.Difficulty != card.Difficulty {
		t.Errorf("Expected Difficulty %f, got %f", card.Difficulty, newCard.Difficulty)
	}
}

func TestCardSerializationLearningState(t *testing.T) {
	// Test card in Learning state with step
	now := time.Now().UTC()
	card := &fsrs.Card{
		CardID:     12346,
		State:      fsrs.StateLearning,
		Step:       1,
		Stability:  2.5,
		Difficulty: 4.1,
		Due:        now.Add(10 * time.Minute),
		LastReview: now,
	}

	dict := card.ToDict()
	newCard := &fsrs.Card{}
	err := newCard.FromDict(dict)

	if err != nil {
		t.Fatalf("FromDict() failed: %v", err)
	}

	if newCard.State != fsrs.StateLearning {
		t.Errorf("Expected Learning state, got %v", newCard.State)
	}

	if newCard.Step != card.Step {
		t.Errorf("Expected Step %d, got %d", card.Step, newCard.Step)
	}
}

func TestCardSerializationEmptyFields(t *testing.T) {
	// Test card with empty fields
	now := time.Now().UTC()
	card := &fsrs.Card{
		CardID:     12347,
		State:      fsrs.StateLearning,
		Step:       0,
		Stability:  0,  // Should be omitted in JSON
		Difficulty: 0,  // Should be omitted in JSON
		Due:        now,
		LastReview: time.Time{}, // Should be nil in JSON
	}

	dict := card.ToDict()

	// These fields should be nil in the dict
	if dict.Stability != nil {
		t.Errorf("Expected Stability to be nil, got %v", dict.Stability)
	}

	if dict.Difficulty != nil {
		t.Errorf("Expected Difficulty to be nil, got %v", dict.Difficulty)
	}

	if dict.LastReview != nil {
		t.Errorf("Expected LastReview to be nil, got %v", dict.LastReview)
	}

	// Test FromDict with nil fields
	newCard := &fsrs.Card{}
	err := newCard.FromDict(dict)
	if err != nil {
		t.Fatalf("FromDict() failed: %v", err)
	}

	if newCard.Stability != 0 {
		t.Errorf("Expected Stability 0, got %f", newCard.Stability)
	}

	if newCard.Difficulty != 0 {
		t.Errorf("Expected Difficulty 0, got %f", newCard.Difficulty)
	}

	if !newCard.LastReview.IsZero() {
		t.Errorf("Expected LastReview to be zero, got %v", newCard.LastReview)
	}
}

func TestCardStateString(t *testing.T) {
	tests := []struct {
		state    fsrs.State
		expected string
	}{
		{fsrs.StateLearning, "Learning"},
		{fsrs.StateReview, "Review"},
		{fsrs.StateRelearning, "Relearning"},
		{fsrs.State(99), "Unknown"}, // Invalid state
	}

	for _, test := range tests {
		result := test.state.String()
		if result != test.expected {
			t.Errorf("State %d: expected '%s', got '%s'", test.state, test.expected, result)
		}
	}
}

func TestRatingString(t *testing.T) {
	tests := []struct {
		rating   fsrs.Rating
		expected string
	}{
		{fsrs.RatingAgain, "Again"},
		{fsrs.RatingHard, "Hard"},
		{fsrs.RatingGood, "Good"},
		{fsrs.RatingEasy, "Easy"},
		{fsrs.Rating(99), "Unknown"}, // Invalid rating
	}

	for _, test := range tests {
		result := test.rating.String()
		if result != test.expected {
			t.Errorf("Rating %d: expected '%s', got '%s'", test.rating, test.expected, result)
		}
	}
}

func TestReviewLogSerialization(t *testing.T) {
	// Create review log with duration
	reviewTime := time.Now().UTC()
	duration := 5000 // 5 seconds
	reviewLog := fsrs.NewReviewLog(12345, fsrs.RatingGood, reviewTime, &duration)

	// Test ToDict
	dict := reviewLog.ToDict()
	if dict == nil {
		t.Fatal("ToDict() returned nil")
	}

	if dict.CardID != reviewLog.CardID {
		t.Errorf("Expected CardID %d, got %d", reviewLog.CardID, dict.CardID)
	}

	if dict.Rating != int(reviewLog.Rating) {
		t.Errorf("Expected Rating %d, got %d", reviewLog.Rating, dict.Rating)
	}

	if dict.ReviewDuration == nil || *dict.ReviewDuration != duration {
		t.Errorf("Expected ReviewDuration %d, got %v", duration, dict.ReviewDuration)
	}

	// Test FromDict
	newReviewLog := &fsrs.ReviewLog{}
	err := newReviewLog.FromDict(dict)
	if err != nil {
		t.Fatalf("FromDict() failed: %v", err)
	}

	if newReviewLog.CardID != reviewLog.CardID {
		t.Errorf("Expected CardID %d, got %d", reviewLog.CardID, newReviewLog.CardID)
	}

	if newReviewLog.Rating != reviewLog.Rating {
		t.Errorf("Expected Rating %v, got %v", reviewLog.Rating, newReviewLog.Rating)
	}

	if newReviewLog.ReviewDuration == nil || *newReviewLog.ReviewDuration != duration {
		t.Errorf("Expected ReviewDuration %d, got %v", duration, newReviewLog.ReviewDuration)
	}
}

func TestReviewLogSerializationNoDuration(t *testing.T) {
	// Create review log without duration
	reviewTime := time.Now().UTC()
	reviewLog := fsrs.NewReviewLog(12346, fsrs.RatingHard, reviewTime, nil)

	dict := reviewLog.ToDict()

	// Duration should be nil
	if dict.ReviewDuration != nil {
		t.Errorf("Expected ReviewDuration to be nil, got %v", dict.ReviewDuration)
	}

	// Test FromDict
	newReviewLog := &fsrs.ReviewLog{}
	err := newReviewLog.FromDict(dict)
	if err != nil {
		t.Fatalf("FromDict() failed: %v", err)
	}

	if newReviewLog.ReviewDuration != nil {
		t.Errorf("Expected ReviewDuration to be nil, got %v", newReviewLog.ReviewDuration)
	}
}

func TestCardDueTime(t *testing.T) {
	// Test that card due time is properly set
	card := fsrs.NewCard()
	if card.Due.IsZero() {
		t.Error("Expected Due time to be set")
	}

	if card.Due.Location() != time.UTC {
		t.Errorf("Expected Due time to be in UTC, got %v", card.Due.Location())
	}
}

func TestCardLastReview(t *testing.T) {
	// Test new card has no last review
	card := fsrs.NewCard()
	if !card.LastReview.IsZero() {
		t.Errorf("Expected LastReview to be zero for new card, got %v", card.LastReview)
	}

	// Test that after review, LastReview is set
	scheduler := fsrs.NewScheduler()
	reviewTime := time.Now().UTC()
	updatedCard, _, err := scheduler.ReviewCard(card, fsrs.RatingGood, reviewTime, nil)

	if err != nil {
		t.Fatalf("ReviewCard() failed: %v", err)
	}

	if updatedCard.LastReview.IsZero() {
		t.Error("Expected LastReview to be set after review")
	}

	if updatedCard.LastReview.Location() != time.UTC {
		t.Errorf("Expected LastReview to be in UTC, got %v", updatedCard.LastReview.Location())
	}
}