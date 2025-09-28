package main

import (
	"fmt"
	"log"
	"time"

	"github.com/yantology/go-fsrs/fsrs"
)

func main() {
	// Create a new FSRS scheduler with default parameters
	scheduler := fsrs.NewScheduler()

	// Create a new card
	card := fsrs.NewCard()
	fmt.Printf("New card created:\n")
	fmt.Printf("  Card ID: %d\n", card.CardID)
	fmt.Printf("  State: %v\n", card.State)
	fmt.Printf("  Due: %v\n", card.Due.Format(time.RFC3339))
	fmt.Printf("  Step: %d\n", card.Step)
	fmt.Println()

	// Simulate a learning session
	reviewTime := time.Now().UTC()
	ratings := []fsrs.Rating{
		fsrs.RatingGood,  // First review (learning step 1)
		fsrs.RatingGood,  // Second review (learning step 2, graduates)
		fsrs.RatingGood,  // First review as graduated card
		fsrs.RatingHard,  // Found it difficult
		fsrs.RatingEasy,  // Found it easy
	}

	for i, rating := range ratings {
		// Adjust review time to be a bit later each time
		reviewTime = reviewTime.Add(time.Duration(i+1) * time.Minute)

		// Review the card
		updatedCard, _, err := scheduler.ReviewCard(card, rating, reviewTime, nil)
		if err != nil {
			log.Fatalf("Review failed: %v", err)
		}

		// Calculate retrievability (probability of recall)
		retrievability := scheduler.GetCardRetrievability(updatedCard, reviewTime)

		fmt.Printf("Review %d (%s):\n", i+1, rating)
		fmt.Printf("  State: %v\n", updatedCard.State)
		fmt.Printf("  Step: %d\n", updatedCard.Step)
		fmt.Printf("  Stability: %.2f\n", updatedCard.Stability)
		fmt.Printf("  Difficulty: %.2f\n", updatedCard.Difficulty)
		fmt.Printf("  Retrievability: %.1f%%\n", retrievability*100)
		fmt.Printf("  Next due: %v\n", updatedCard.Due.Format(time.RFC3339))
		fmt.Printf("  Review duration: %v\n", "N/A")
		fmt.Println()

		// Update card for next iteration
		card = updatedCard
	}

	// Demonstrate serialization
	fmt.Println("=== Serialization Demo ===")

	// Serialize card to dictionary
	cardDict := card.ToDict()
	fmt.Printf("Card serialized successfully\n")

	// Serialize scheduler configuration
	schedulerDict := scheduler.ToJSONDict()
	fmt.Printf("Scheduler serialized with %d parameters\n", len(schedulerDict.Parameters))

	// Create new objects from serialized data
	newCard := &fsrs.Card{}
	err := newCard.FromDict(cardDict)
	if err != nil {
		log.Fatalf("Failed to deserialize card: %v", err)
	}

	newScheduler := fsrs.NewScheduler()
	err = newScheduler.FromJSONDict(schedulerDict)
	if err != nil {
		log.Fatalf("Failed to deserialize scheduler: %v", err)
	}

	fmt.Println("Deserialization successful!")

	// Test that deserialized objects work
	testReviewTime := time.Now().UTC()
	testCard, testReviewLog, err := newScheduler.ReviewCard(newCard, fsrs.RatingGood, testReviewTime, nil)
	if err != nil {
		log.Fatalf("Failed to review with deserialized objects: %v", err)
	}

	fmt.Printf("Test review with deserialized objects successful!\n")
	fmt.Printf("  New stability: %.2f\n", testCard.Stability)
	fmt.Printf("  New difficulty: %.2f\n", testCard.Difficulty)
	fmt.Printf("  Review rating: %s\n", testReviewLog.Rating)
}

func demonstrateCustomScheduler() {
	fmt.Println("\n=== Custom Scheduler Demo ===")

	// Create custom parameters (these would typically come from optimization)
	customParams := [21]float64{
		0.3,   // w0
		1.4,   // w1
		2.5,   // w2
		8.5,   // w3
		6.8,   // w4
		0.9,   // w5
		3.2,   // w6
		0.002, // w7
		2.0,   // w8
		0.2,   // w9
		0.85,  // w10
		1.6,   // w11
		0.07,  // w12
		0.3,   // w13
		1.7,   // w14
		0.65,  // w15
		2.0,   // w16
		0.6,   // w17
		0.1,   // w18
		0.07,  // w19
		0.17,  // w20 (DECAY)
	}

	// Create custom configuration
	config := &fsrs.SchedulerConfig{
		Parameters:       customParams,
		DesiredRetention: 0.85,        // Lower retention = fewer reviews
		LearningSteps:    []time.Duration{time.Minute, 5 * time.Minute},
		RelearningSteps:  []time.Duration{5 * time.Minute},
		MaximumInterval:  18000,       // ~50 years
		EnableFuzzing:    false,       // Disable for predictable tests
	}

	customScheduler := fsrs.NewSchedulerWithConfig(config)

	// Test the custom scheduler
	card := fsrs.NewCard()
	reviewTime := time.Now().UTC()

	updatedCard, _, err := customScheduler.ReviewCard(card, fsrs.RatingGood, reviewTime, nil)
	if err != nil {
		log.Fatalf("Custom scheduler review failed: %v", err)
	}

	fmt.Printf("Custom scheduler test successful!\n")
	fmt.Printf("  Desired retention: %.1f%%\n", config.DesiredRetention*100)
	fmt.Printf("  Card stability after first review: %.2f\n", updatedCard.Stability)
	fmt.Printf("  Card difficulty after first review: %.2f\n", updatedCard.Difficulty)
}