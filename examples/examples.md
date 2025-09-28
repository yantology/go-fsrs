# FSRS Examples - Basic Usage

## 📋 Table of Contents
- [New Card Example](#new-card-example)
- [Existing Card Example](#existing-card-example)

## 🆕 New Card Example

```go
package main

import (
    "fmt"
    "time"

    "github.com/yantology/go-fsrs/fsrs"
)

func main() {
    scheduler := fsrs.NewScheduler()
    reviewTime := time.Now().UTC()

    // INPUT: Create brand new card
    card := fsrs.NewCard()
    fmt.Printf("=== INPUT (New Card) ===\n")
    fmt.Printf("State: %v\n", card.State)
    fmt.Printf("Stability: %.2f\n", card.Stability)
    fmt.Printf("Difficulty: %.2f\n", card.Difficulty)
    fmt.Printf("Due: %v\n", card.Due.Format(time.RFC3339))
    fmt.Printf("Last Review: %v\n", card.LastReview.Format(time.RFC3339))
    fmt.Println()

    // Review with user rating
    updatedCard, reviewLog, err := scheduler.ReviewCard(card, fsrs.RatingGood, reviewTime, nil)
    if err != nil {
        panic(err)
    }

    // OUTPUT: Card after first review
    fmt.Printf("=== OUTPUT (After Review) ===\n")
    fmt.Printf("Rating: %s\n", reviewLog.Rating)
    fmt.Printf("State: %v\n", updatedCard.State)
    fmt.Printf("Stability: %.2f\n", updatedCard.Stability)
    fmt.Printf("Difficulty: %.2f\n", updatedCard.Difficulty)
    fmt.Printf("Due: %v\n", updatedCard.Due.Format(time.RFC3339))
    fmt.Printf("Last Review: %v\n", updatedCard.LastReview.Format(time.RFC3339))
}
```

**Input:**
- New card (State=Learning, Stability=0.0, Difficulty=5.0)
- User rating: Good (3)
- Review time: Current time

**Output:**
- Updated card (State=Learning, Stability≈2.0, Difficulty≈4.8)
- Next due time: ~10 minutes later
- Review log for optimization

---

## 📁 Existing Card Example

```go
package main

import (
    "fmt"
    "time"

    "github.com/yantology/go-fsrs/fsrs"
)

func main() {
    scheduler := fsrs.NewScheduler()
    reviewTime := time.Now().UTC()

    // INPUT: Create card with existing data (from saved state)
    existingData := map[string]interface{}{
        "card_id":     123,
        "state":       1,  // Review state
        "step":        0,
        "stability":   8.5,
        "difficulty":  6.2,
        "due":         "2024-01-15T10:00:00Z",
        "last_review": "2024-01-10T10:00:00Z",
    }

    card := &fsrs.Card{}
    if err := card.FromDict(existingData); err != nil {
        panic(err)
    }

    fmt.Printf("=== INPUT (Existing Card) ===\n")
    fmt.Printf("Card ID: %d\n", card.CardID)
    fmt.Printf("State: %v\n", card.State)
    fmt.Printf("Stability: %.2f\n", card.Stability)
    fmt.Printf("Difficulty: %.2f\n", card.Difficulty)
    fmt.Printf("Due: %v\n", card.Due.Format(time.RFC3339))
    fmt.Printf("Last Review: %v\n", card.LastReview.Format(time.RFC3339))
    fmt.Println()

    // Review with user rating
    updatedCard, reviewLog, err := scheduler.ReviewCard(card, fsrs.RatingGood, reviewTime, nil)
    if err != nil {
        panic(err)
    }

    // OUTPUT: Card after review
    fmt.Printf("=== OUTPUT (After Review) ===\n")
    fmt.Printf("Rating: %s\n", reviewLog.Rating)
    fmt.Printf("State: %v\n", updatedCard.State)
    fmt.Printf("Stability: %.2f\n", updatedCard.Stability)
    fmt.Printf("Difficulty: %.2f\n", updatedCard.Difficulty)
    fmt.Printf("Due: %v\n", updatedCard.Due.Format(time.RFC3339))
    fmt.Printf("Last Review: %v\n", updatedCard.LastReview.Format(time.RFC3339))
}
```

**Input:**
- Existing card (State=Review, Stability=8.5, Difficulty=6.2)
- Card ID: 123
- User rating: Good (3)
- Review time: Current time

**Output:**
- Updated card (State=Review, Stability≈10.2, Difficulty≈6.0)
- Next due time: ~1 week later
- Review log for optimization

---

## 📊 Key Differences

| Aspect | New Card | Existing Card |
|--------|-----------|----------------|
| **Creation** | `fsrs.NewCard()` | `card.FromDict(data)` |
| **State** | Learning (0) | Review (1) |
| **Stability** | 0.0 | 8.5 (from previous) |
| **Difficulty** | 5.0 | 6.2 (from previous) |
| **Due Time** | Now | Scheduled (Jan 15) |
| **Card ID** | Auto-generated | 123 (preserved) |

## 🔄 Batch Processing Example

```go
package main

import (
    "fmt"
    "time"

    "github.com/yantology/go-fsrs/fsrs"
)

func main() {
    scheduler := fsrs.NewScheduler()
    reviewTime := time.Now().UTC()

    // INPUT: Multiple cards with dummy data
    dummyCards := []map[string]interface{}{
        {
            "card_id":     101,
            "state":       1,  // Review
            "stability":   5.2,
            "difficulty":  4.8,
            "due":         "2024-01-15T10:00:00Z",
            "last_review": "2024-01-10T10:00:00Z",
        },
        {
            "card_id":     102,
            "state":       0,  // Learning
            "stability":   1.5,
            "difficulty":  6.0,
            "due":         "2024-01-15T11:00:00Z",
            "last_review": "2024-01-15T10:50:00Z",
        },
        {
            "card_id":     103,
            "state":       1,  // Review
            "stability":   12.3,
            "difficulty":  3.5,
            "due":         "2024-01-20T10:00:00Z",
            "last_review": "2024-01-13T10:00:00Z",
        },
    }

    // User ratings for each card
    ratings := []fsrs.Rating{
        fsrs.RatingGood,   // Card 101
        fsrs.RatingEasy,   // Card 102
        fsrs.RatingHard,   // Card 103
    }

    fmt.Printf("=== INPUT (Batch Processing) ===\n")
    fmt.Printf("Processing %d cards...\n\n", len(dummyCards))

    // Process each card
    for i, cardData := range dummyCards {
        // Load card from dummy data
        card := &fsrs.Card{}
        if err := card.FromDict(cardData); err != nil {
            panic(err)
        }

        fmt.Printf("Card %d BEFORE review:\n", card.CardID)
        fmt.Printf("  State: %v, Stability: %.2f, Difficulty: %.2f\n",
            card.State, card.Stability, card.Difficulty)

        // Review the card
        updatedCard, reviewLog, err := scheduler.ReviewCard(card, ratings[i], reviewTime, nil)
        if err != nil {
            panic(err)
        }

        fmt.Printf("Card %d AFTER review (%s):\n", card.CardID, reviewLog.Rating)
        fmt.Printf("  State: %v, Stability: %.2f, Difficulty: %.2f\n",
            updatedCard.State, updatedCard.Stability, updatedCard.Difficulty)
        fmt.Printf("  Next Due: %v\n\n", updatedCard.Due.Format("2006-01-02 15:04"))
    }

    fmt.Printf("=== BATCH COMPLETE ===\n")
    fmt.Printf("All %d cards processed successfully!\n", len(dummyCards))
}
```

**Input:**
- 3 cards with dummy data (different states, stability, difficulty)
- User ratings: Good, Easy, Hard
- Review time: Current time

**Output:**
- Each card updated individually based on its existing state
- Different intervals calculated based on performance
- Complete batch processing summary

---

## 📋 Card Properties & Review Logs

### Card Properties for Next Review

```go
package main

import (
    "fmt"
    "time"

    "github.com/yantology/go-fsrs/fsrs"
)

func main() {
    scheduler := fsrs.NewScheduler()
    reviewTime := time.Now().UTC()

    // Create a new card and review it
    card := fsrs.NewCard()
    updatedCard, reviewLog, err := scheduler.ReviewCard(card, fsrs.RatingGood, reviewTime, nil)
    if err != nil {
        panic(err)
    }

    fmt.Printf("=== CARD PROPERTIES FOR NEXT REVIEW ===\n")
    fmt.Printf("Card ID: %d\n", updatedCard.CardID)
    fmt.Printf("Current State: %v\n", updatedCard.State)
    fmt.Printf("Current Step: %d\n", updatedCard.Step)
    fmt.Printf("Stability: %.2f (memory strength)\n", updatedCard.Stability)
    fmt.Printf("Difficulty: %.2f (card hardness)\n", updatedCard.Difficulty)
    fmt.Printf("Last Review: %v\n", updatedCard.LastReview.Format(time.RFC3339))
    fmt.Printf("Next Due: %v\n", updatedCard.Due.Format(time.RFC3339))

    // Calculate retrievability (probability of recall)
    retrievability := scheduler.GetCardRetrievability(updatedCard, reviewTime)
    fmt.Printf("Retrievability: %.1f%% (chance of remembering)\n", retrievability*100)

    fmt.Println()
    fmt.Printf("=== WHAT TO SAVE FOR NEXT REVIEW ===\n")
    fmt.Printf("Save these properties to database/storage:\n")
    fmt.Printf("- Card ID: %d\n", updatedCard.CardID)
    fmt.Printf("- State: %v\n", updatedCard.State)
    fmt.Printf("- Step: %d\n", updatedCard.Step)
    fmt.Printf("- Stability: %.2f\n", updatedCard.Stability)
    fmt.Printf("- Difficulty: %.2f\n", updatedCard.Difficulty)
    fmt.Printf("- Due Time: %v\n", updatedCard.Due.Format(time.RFC3339))
    fmt.Printf("- Last Review: %v\n", updatedCard.LastReview.Format(time.RFC3339))
}
```

**Properties to Save for Next Review:**
- `CardID` - Unique identifier
- `State` - Learning/Review/Relearning state
- `Step` - Current learning step (0 for review)
- `Stability` - Memory strength (higher = longer intervals)
- `Difficulty` - Card hardness (1-10 scale)
- `Due` - When card should be reviewed next
- `LastReview` - When card was last reviewed

### Review Logs for Optimization

```go
package main

import (
    "encoding/json"
    "fmt"
    "time"

    "github.com/yantology/go-fsrs/fsrs"
)

func main() {
    scheduler := fsrs.NewScheduler()
    reviewTime := time.Now().UTC()

    // Create and review card
    card := fsrs.NewCard()
    updatedCard, reviewLog, err := scheduler.ReviewCard(card, fsrs.RatingGood, reviewTime, nil)
    if err != nil {
        panic(err)
    }

    fmt.Printf("=== REVIEW LOG FOR OPTIMIZATION ===\n")
    fmt.Printf("Review Log Properties:\n")
    fmt.Printf("Card ID: %d\n", reviewLog.CardID)
    fmt.Printf("Rating: %s\n", reviewLog.Rating)
    fmt.Printf("Review Time: %v\n", reviewLog.ReviewDatetime.Format(time.RFC3339))
    fmt.Printf("Review Duration: %v\n", func() string {
        if reviewLog.ReviewDuration != nil {
            return fmt.Sprintf("%d ms", *reviewLog.ReviewDuration)
        }
        return "N/A"
    }())

    fmt.Println()
    fmt.Printf("=== OPTIMIZATION DATA (JSON) ===\n")

    // Convert to dictionary for storage
    logData := reviewLog.ToDict()
    jsonData, _ := json.MarshalIndent(logData, "", "  ")
    fmt.Printf("%s\n", string(jsonData))

    fmt.Println()
    fmt.Printf("=== CARD STATE FOR OPTIMIZATION ===\n")

    // Card state also needed for optimization
    cardData := updatedCard.ToDict()
    cardJson, _ := json.MarshalIndent(cardData, "", "  ")
    fmt.Printf("%s\n", string(cardJson))

    fmt.Println()
    fmt.Printf("=== WHAT TO COLLECT FOR OPTIMIZATION ===\n")
    fmt.Printf("Collect this data for Python optimizer:\n")
    fmt.Printf("- Card ID: %d\n", reviewLog.CardID)
    fmt.Printf("- Rating: %s (1=Again, 2=Hard, 3=Good, 4=Easy)\n", reviewLog.Rating)
    fmt.Printf("- Review Datetime: %v\n", reviewLog.ReviewDatetime.Format(time.RFC3339))
    fmt.Printf("- Review Duration: %v (optional, for difficulty analysis)\n", func() string {
        if reviewLog.ReviewDuration != nil {
            return fmt.Sprintf("%d ms", *reviewLog.ReviewDuration)
        }
        return "N/A"
    }())
    fmt.Printf("- Card State Before Review: (from previous saved state)\n")
    fmt.Printf("- Card State After Review: (current state)\n")
}
```

**Data to Collect for Optimization:**
- `CardID` - Link to card data
- `Rating` - User performance (1-4 scale)
- `ReviewDatetime` - When review occurred
- `ReviewDuration` - How long user took to answer (optional)
- `CardStateBefore` - State before review (for analysis)
- `CardStateAfter` - State after review (for tracking)

### Complete Storage Pattern

```go
// Save card state for next review
cardDict := updatedCard.ToDict()
saveToDatabase(cardID, cardDict)

// Save review log for optimization
reviewDict := reviewLog.ToDict()
saveReviewLog(reviewDict)

// Load card for next review
loadedCard := &fsrs.Card{}
loadedCard.FromDict(loadFromDatabase(cardID))

// Export data for Python optimizer
optimizationData := []map[string]interface{}{
    {
        "card_id":         reviewLog.CardID,
        "rating":          int(reviewLog.Rating),
        "review_datetime": reviewLog.ReviewDatetime.Format(time.RFC3339),
        "review_duration": reviewLog.ReviewDuration,
        "card_state_before": previousCardState,
        "card_state_after":  cardDict,
    }
}
```

---

## 💡 Usage Patterns

```go
// Single new card
card := fsrs.NewCard()
updatedCard, reviewLog, _ := scheduler.ReviewCard(card, rating, time, nil)
// Save card.ToDict() for next review
// Save reviewLog.ToDict() for optimization

// Single existing card
card := &fsrs.Card{}
card.FromDict(savedData)
updatedCard, reviewLog, _ := scheduler.ReviewCard(card, rating, time, nil)
// Save updatedCard.ToDict() for next review
// Save reviewLog.ToDict() for optimization

// Batch processing multiple cards
for _, cardData := range dummyCards {
    card := &fsrs.Card{}
    card.FromDict(cardData)
    updatedCard, reviewLog, _ := scheduler.ReviewCard(card, ratings[i], time, nil)
    // Save card and review log data...
}
```