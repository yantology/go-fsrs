package tests

import (
	"testing"
	"time"

	"github.com/yantology/go-fsrs/fsrs"
)

func TestFullLearningCycle(t *testing.T) {
	scheduler := fsrs.NewScheduler()
	card := fsrs.NewCard()
	reviewTime := time.Now().UTC()

	// Simulate a complete learning cycle
	ratings := []fsrs.Rating{
		fsrs.RatingGood,  // First learning step
		fsrs.RatingGood,  // Second learning step (should graduate)
		fsrs.RatingGood,  // First review
		fsrs.RatingAgain, // Forgot card (go to relearning)
		fsrs.RatingGood,  // Relearning step
		fsrs.RatingGood,  // Back to review
	}

	for i, rating := range ratings {
		var err error
		card, _, err = scheduler.ReviewCard(card, rating, reviewTime, nil)
		if err != nil {
			t.Fatalf("Review %d failed: %v", i+1, err)
		}

		t.Logf("Review %d (%s): State=%v, Step=%d, Stability=%.2f, Difficulty=%.2f, Due=%v",
			i+1, rating, card.State, card.Step, card.Stability, card.Difficulty, card.Due.Format(time.RFC3339))
	}

	// Final card should be in Review state
	if card.State != fsrs.StateReview {
		t.Errorf("Expected final state to be Review, got %v", card.State)
	}
}

func TestDifferentRatingsImpact(t *testing.T) {
	scheduler := fsrs.NewScheduler()
	reviewTime := time.Now().UTC()

	// Test different rating patterns
	testCases := []struct {
		name     string
		ratings  []fsrs.Rating
		minStab  float64
		maxStab  float64
	}{
		{
			name:    "All Easy",
			ratings: []fsrs.Rating{fsrs.RatingEasy, fsrs.RatingEasy, fsrs.RatingEasy},
			minStab: 10.0, // Easy ratings should give high stability
			maxStab: 100.0,
		},
		{
			name:    "Mixed Ratings",
			ratings: []fsrs.Rating{fsrs.RatingGood, fsrs.RatingHard, fsrs.RatingGood},
			minStab: 1.0,
			maxStab: 10.0,
		},
		{
			name:    "All Again",
			ratings: []fsrs.Rating{fsrs.RatingAgain, fsrs.RatingAgain, fsrs.RatingAgain},
			minStab: 0.01,
			maxStab: 0.5,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			card := fsrs.NewCard()

			for _, rating := range tc.ratings {
				var err error
				card, _, err = scheduler.ReviewCard(card, rating, reviewTime, nil)
				if err != nil {
					t.Fatalf("ReviewCard failed: %v", err)
				}
			}

			if card.Stability < tc.minStab || card.Stability > tc.maxStab {
				t.Errorf("Expected stability between %.1f and %.1f, got %.2f",
					tc.minStab, tc.maxStab, card.Stability)
			}

			t.Logf("Final stability: %.2f, difficulty: %.2f", card.Stability, card.Difficulty)
		})
	}
}

func TestTimeBasedReviews(t *testing.T) {
	scheduler := fsrs.NewScheduler()
	card := fsrs.NewCard()

	// Get card to review state first
	baseTime := time.Now().UTC()
	card, _, _ = scheduler.ReviewCard(card, fsrs.RatingGood, baseTime, nil)
	card, _, _ = scheduler.ReviewCard(card, fsrs.RatingGood, baseTime, nil) // Graduate to review

	// Test reviews at different times
	testCases := []struct {
		name          string
		daysSinceLast int
		expectedStab  float64
	}{
		{"Same day", 0, 8.0},
		{"Next day", 1, 7.5},
		{"Week later", 7, 6.0},
		{"Month later", 30, 4.0},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			cardCopy := *card
			reviewTime := cardCopy.LastReview.Add(time.Duration(tc.daysSinceLast) * 24 * time.Hour)

			updatedCard, _, err := scheduler.ReviewCard(&cardCopy, fsrs.RatingGood, reviewTime, nil)
			if err != nil {
				t.Fatalf("ReviewCard failed: %v", err)
			}

			// Stability should generally decrease as time between reviews increases
			t.Logf("Days since last: %d, Stability: %.2f", tc.daysSinceLast, updatedCard.Stability)

			// Verify retrievability is reasonable
			retrievability := scheduler.GetCardRetrievability(updatedCard, reviewTime)
			if retrievability < 0 || retrievability > 1 {
				t.Errorf("Retrievability should be between 0 and 1, got %f", retrievability)
			}
		})
	}
}

func TestSerializationRoundTrip(t *testing.T) {
	scheduler := fsrs.NewScheduler()
	card := fsrs.NewCard()
	reviewTime := time.Now().UTC()

	// Perform some reviews to set up the card
	card, _, _ = scheduler.ReviewCard(card, fsrs.RatingGood, reviewTime, nil)
	card, _, _ = scheduler.ReviewCard(card, fsrs.RatingHard, reviewTime, nil)
	card, _, _ = scheduler.ReviewCard(card, fsrs.RatingEasy, reviewTime, nil)

	// Serialize and deserialize the card
	dict := card.ToDict()
	newCard := &fsrs.Card{}
	err := newCard.FromDict(dict)
	if err != nil {
		t.Fatalf("Card FromDict failed: %v", err)
	}

	// Verify all fields match
	if newCard.CardID != card.CardID {
		t.Errorf("CardID mismatch: %d vs %d", card.CardID, newCard.CardID)
	}

	if newCard.State != card.State {
		t.Errorf("State mismatch: %v vs %v", card.State, newCard.State)
	}

	if newCard.Step != card.Step {
		t.Errorf("Step mismatch: %d vs %d", card.Step, newCard.Step)
	}

	if newCard.Stability != card.Stability {
		t.Errorf("Stability mismatch: %f vs %f", card.Stability, newCard.Stability)
	}

	if newCard.Difficulty != card.Difficulty {
		t.Errorf("Difficulty mismatch: %f vs %f", card.Difficulty, newCard.Difficulty)
	}

	if !newCard.Due.Equal(card.Due) {
		t.Errorf("Due time mismatch: %v vs %v", card.Due, newCard.Due)
	}

	if !newCard.LastReview.Equal(card.LastReview) {
		t.Errorf("LastReview mismatch: %v vs %v", card.LastReview, newCard.LastReview)
	}

	// Test scheduler serialization too
	schedulerDict := scheduler.ToJSONDict()
	newScheduler := fsrs.NewScheduler()
	err = newScheduler.FromJSONDict(schedulerDict)
	if err != nil {
		t.Fatalf("Scheduler FromJSONDict failed: %v", err)
	}

	// Test that both schedulers produce the same results
	testCard := fsrs.NewCard()
	result1, _, err1 := scheduler.ReviewCard(testCard, fsrs.RatingGood, reviewTime, nil)
	result2, _, err2 := newScheduler.ReviewCard(testCard, fsrs.RatingGood, reviewTime, nil)

	if err1 != nil || err2 != nil {
		t.Fatalf("ReviewCard failed with serialized scheduler")
	}

	if result1.Stability != result2.Stability {
		t.Errorf("Scheduler serialization mismatch: stability %f vs %f",
			result1.Stability, result2.Stability)
	}
}

func TestMultipleCardsProgression(t *testing.T) {
	scheduler := fsrs.NewScheduler()
	reviewTime := time.Now().UTC()

	// Create multiple cards and track their progression
	cards := make([]*fsrs.Card, 5)
	for i := range cards {
		cards[i] = fsrs.NewCardWithID(int64(1000 + i))
	}

	// Review all cards with different patterns
	patterns := [][]fsrs.Rating{
		{fsrs.RatingGood, fsrs.RatingGood, fsrs.RatingGood},      // Fast learner
		{fsrs.RatingHard, fsrs.RatingGood, fsrs.RatingHard},     // Struggler
		{fsrs.RatingAgain, fsrs.RatingGood, fsrs.RatingEasy},     // Recovered
		{fsrs.RatingEasy, fsrs.RatingEasy, fsrs.RatingEasy},      // Easy mode
		{fsrs.RatingGood, fsrs.RatingAgain, fsrs.RatingGood},     // Inconsistent
	}

	for round := 0; round < 3; round++ {
		for i, card := range cards {
			rating := patterns[i][round]
			var err error
			cards[i], _, err = scheduler.ReviewCard(card, rating, reviewTime, nil)
			if err != nil {
				t.Fatalf("Card %d review %d failed: %v", i, round+1, err)
			}
		}
	}

	// Check that cards have different progressions based on their rating patterns
	t.Logf("Final card states:")
	for i, card := range cards {
		t.Logf("Card %d: State=%v, Stability=%.2f, Difficulty=%.2f, Due=%v",
			i, card.State, card.Stability, card.Difficulty,
			card.Due.Format(time.RFC3339))
	}

	// The easy-mode card should have highest stability
	easyCard := cards[3]
	hardCard := cards[1]

	if easyCard.Stability <= hardCard.Stability {
		t.Errorf("Expected easy card (%.2f) to have higher stability than hard card (%.2f)",
			easyCard.Stability, hardCard.Stability)
	}
}

func TestRealWorldScenario(t *testing.T) {
	scheduler := fsrs.NewScheduler()
	card := fsrs.NewCard()

	// Simulate a realistic learning scenario
	baseTime := time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC)
	scenario := []struct {
		date   time.Time
		rating fsrs.Rating
		note   string
	}{
		{baseTime, fsrs.RatingGood, "First encounter - learning"},
		{baseTime.Add(1 * time.Minute), fsrs.RatingGood, "Second step - learning"},
		{baseTime.Add(10 * time.Minute), fsrs.RatingGood, "Graduated to review"},
		{baseTime.Add(1 * 24 * time.Hour), fsrs.RatingGood, "First daily review"},
		{baseTime.Add(4 * 24 * time.Hour), fsrs.RatingHard, "Struggled a bit"},
		{baseTime.Add(7 * 24 * time.Hour), fsrs.RatingGood, "Recovered"},
		{baseTime.Add(20 * 24 * time.Hour), fsrs.RatingEasy, "Found it easy"},
	}

	for i, step := range scenario {
		var err error
		card, _, err = scheduler.ReviewCard(card, step.rating, step.date, nil)
		if err != nil {
			t.Fatalf("Step %d (%s) failed: %v", i+1, step.note, err)
		}

		retrievability := scheduler.GetCardRetrievability(card, step.date)
		t.Logf("Step %d (%s): State=%v, Stability=%.2f, Difficulty=%.2f, Retrievability=%.3f, Due=%v",
			i+1, step.note, card.State, card.Stability, card.Difficulty, retrievability,
			card.Due.Format("2006-01-02"))
	}

	// Final verification
	if card.State != fsrs.StateReview {
		t.Errorf("Expected final state to be Review, got %v", card.State)
	}

	if card.Stability < 5.0 {
		t.Errorf("Expected reasonable stability after easy progression, got %.2f", card.Stability)
	}

	if card.Difficulty < 1.0 || card.Difficulty > 10.0 {
		t.Errorf("Expected difficulty within bounds, got %.2f", card.Difficulty)
	}
}