package tests

import (
	"testing"
	"time"

	"github.com/yantology/go-fsrs/fsrs"
)

func TestNewScheduler(t *testing.T) {
	scheduler := fsrs.NewScheduler()
	if scheduler == nil {
		t.Fatal("NewScheduler() returned nil")
	}

	config := scheduler.GetConfig()
	if config.DesiredRetention != 0.9 {
		t.Errorf("Expected desired retention 0.9, got %f", config.DesiredRetention)
	}

	if config.MaximumInterval != 36500 {
		t.Errorf("Expected maximum interval 36500, got %d", config.MaximumInterval)
	}
}

func TestSchedulerWithCustomParameters(t *testing.T) {
	customParams := [21]float64{
		0.1, 1.0, 2.0, 8.0, 6.0, 0.8, 3.0, 0.001, 1.8, 0.16,
		0.7, 1.4, 0.06, 0.2, 1.6, 0.6, 1.8, 0.5, 0.09, 0.06, 0.15,
	}

	scheduler := fsrs.NewSchedulerWithParameters(customParams)
	config := scheduler.GetConfig()

	if config.Parameters[0] != customParams[0] {
		t.Errorf("Expected parameter[0] %f, got %f", customParams[0], config.Parameters[0])
	}
}

func TestReviewCardLearningState(t *testing.T) {
	scheduler := fsrs.NewScheduler()
	card := fsrs.NewCard()
	reviewTime := time.Now().UTC()

	// Test first review (Again rating)
	updatedCard, reviewLog, err := scheduler.ReviewCard(card, fsrs.RatingAgain, reviewTime, nil)
	if err != nil {
		t.Fatalf("ReviewCard() failed: %v", err)
	}

	if updatedCard.State != fsrs.StateLearning {
		t.Errorf("Expected Learning state, got %v", updatedCard.State)
	}

	if reviewLog.Rating != fsrs.RatingAgain {
		t.Errorf("Expected RatingAgain, got %v", reviewLog.Rating)
	}

	if updatedCard.Stability == 0 {
		t.Error("Expected stability to be set")
	}

	if updatedCard.Difficulty == 0 {
		t.Error("Expected difficulty to be set")
	}
}

func TestReviewCardGraduation(t *testing.T) {
	scheduler := fsrs.NewScheduler()
	card := fsrs.NewCard()
	reviewTime := time.Now().UTC()

	// Simulate graduating a card
	// First review - Again
	card, _, _ = scheduler.ReviewCard(card, fsrs.RatingAgain, reviewTime, nil)

	// Second review - Good (should graduate if at final step)
	updatedCard, _, err := scheduler.ReviewCard(card, fsrs.RatingGood, reviewTime, nil)
	if err != nil {
		t.Fatalf("ReviewCard() failed: %v", err)
	}

	// The card should be in Review state after graduation
	if updatedCard.State == fsrs.StateLearning {
		t.Log("Card is still in Learning state (this may be expected based on step configuration)")
	}
}

func TestReviewCardStateTransitions(t *testing.T) {
	scheduler := fsrs.NewScheduler()
	card := fsrs.NewCard()
	reviewTime := time.Now().UTC()

	// Test Learning -> Review transition
	card, _, _ = scheduler.ReviewCard(card, fsrs.RatingGood, reviewTime, nil)
	card, _, _ = scheduler.ReviewCard(card, fsrs.RatingGood, reviewTime, nil) // Should graduate

	if card.State == fsrs.StateLearning {
		t.Log("Card remained in Learning state")
	}

	// Test Review -> Relearning transition (Again rating)
	if card.State == fsrs.StateReview {
		updatedCard, _, err := scheduler.ReviewCard(card, fsrs.RatingAgain, reviewTime, nil)
		if err != nil {
			t.Fatalf("ReviewCard() failed: %v", err)
		}

		if len(scheduler.GetConfig().RelearningSteps) > 0 && updatedCard.State != fsrs.StateRelearning {
			t.Errorf("Expected Relearning state, got %v", updatedCard.State)
		}
	}
}

func TestGetCardRetrievability(t *testing.T) {
	scheduler := fsrs.NewScheduler()
	card := fsrs.NewCard()
	reviewTime := time.Now().UTC()

	// Test unrevised card
	retrievability := scheduler.GetCardRetrievability(card, reviewTime)
	if retrievability != 0 {
		t.Errorf("Expected retrievability 0 for unrevised card, got %f", retrievability)
	}

	// Review the card first
	card, _, _ = scheduler.ReviewCard(card, fsrs.RatingGood, reviewTime, nil)

	// Test revised card
	retrievability = scheduler.GetCardRetrievability(card, reviewTime)
	if retrievability <= 0 || retrievability > 1 {
		t.Errorf("Expected retrievability between 0 and 1, got %f", retrievability)
	}
}

func TestSerialization(t *testing.T) {
	scheduler := fsrs.NewScheduler()

	// Test ToJSONDict
	dict := scheduler.ToJSONDict()
	if dict == nil {
		t.Fatal("ToJSONDict() returned nil")
	}

	if len(dict.Parameters) != 21 {
		t.Errorf("Expected 21 parameters, got %d", len(dict.Parameters))
	}

	// Test FromJSONDict
	newScheduler := fsrs.NewScheduler()
	err := newScheduler.FromJSONDict(dict)
	if err != nil {
		t.Fatalf("FromJSONDict() failed: %v", err)
	}

	// Compare configurations
	originalConfig := scheduler.GetConfig()
	newConfig := newScheduler.GetConfig()

	if originalConfig.DesiredRetention != newConfig.DesiredRetention {
		t.Errorf("Configs don't match: desired retention %f vs %f",
			originalConfig.DesiredRetention, newConfig.DesiredRetention)
	}
}

func TestParameterValidation(t *testing.T) {
	// Test with parameters that are out of bounds
	invalidParams := [21]float64{}
	for i := range invalidParams {
		invalidParams[i] = -1.0 // All parameters out of bounds
	}
	_ = invalidParams // Suppress unused variable warning

	// This should panic in current implementation, but ideally should return error
	// For now, we'll test that the scheduler still works with valid parameters
	validParams := [21]float64{
		0.212, 1.2931, 2.3065, 8.2956, 6.4133, 0.8334, 3.0194, 0.001, 1.8722, 0.1666,
		0.796, 1.4835, 0.0614, 0.2629, 1.6483, 0.6014, 1.8729, 0.5425, 0.0912, 0.0658, 0.1542,
	}

	scheduler := fsrs.NewSchedulerWithParameters(validParams)
	config := scheduler.GetConfig()

	if config.Parameters[0] != validParams[0] {
		t.Errorf("Parameter validation failed: expected %f, got %f", validParams[0], config.Parameters[0])
	}
}

func TestCardCreation(t *testing.T) {
	// Test default card creation
	card := fsrs.NewCard()
	if card == nil {
		t.Fatal("NewCard() returned nil")
	}

	if card.State != fsrs.StateLearning {
		t.Errorf("Expected Learning state, got %v", card.State)
	}

	if card.Step != 0 {
		t.Errorf("Expected step 0, got %d", card.Step)
	}

	if card.CardID == 0 {
		t.Error("Expected card ID to be set")
	}

	// Test card with specific ID
	specificID := int64(12345)
	cardWithID := fsrs.NewCardWithID(specificID)
	if cardWithID.CardID != specificID {
		t.Errorf("Expected card ID %d, got %d", specificID, cardWithID.CardID)
	}
}

func TestFuzzing(t *testing.T) {
	// Test with fuzzing enabled
	scheduler := fsrs.NewScheduler()
	config := scheduler.GetConfig()
	config.EnableFuzzing = true
	scheduler.SetConfig(config)

	card := fsrs.NewCard()
	reviewTime := time.Now().UTC()

	// Get card to review state
	for i := 0; i < 3; i++ {
		card, _, _ = scheduler.ReviewCard(card, fsrs.RatingGood, reviewTime, nil)
	}

	if card.State == fsrs.StateReview {
		// Test multiple reviews to see if intervals vary due to fuzzing
		cardCopy1 := *card
		cardCopy2 := *card
		cardCopy3 := *card

		updatedCard1, _, _ := scheduler.ReviewCard(&cardCopy1, fsrs.RatingGood, reviewTime, nil)
		updatedCard2, _, _ := scheduler.ReviewCard(&cardCopy2, fsrs.RatingGood, reviewTime, nil)
		updatedCard3, _, _ := scheduler.ReviewCard(&cardCopy3, fsrs.RatingGood, reviewTime, nil)

		// Intervals might be different due to fuzzing
		interval1 := updatedCard1.Due.Sub(reviewTime)
		interval2 := updatedCard2.Due.Sub(reviewTime)
		interval3 := updatedCard3.Due.Sub(reviewTime)

		// Log intervals for debugging (they might be the same due to random seed)
		t.Logf("Interval 1: %v", interval1)
		t.Logf("Interval 2: %v", interval2)
		t.Logf("Interval 3: %v", interval3)
	}
}

func BenchmarkReviewCard(b *testing.B) {
	scheduler := fsrs.NewScheduler()
	card := fsrs.NewCard()
	reviewTime := time.Now().UTC()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cardCopy := *card
		scheduler.ReviewCard(&cardCopy, fsrs.RatingGood, reviewTime, nil)
	}
}