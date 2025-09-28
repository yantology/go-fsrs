package fsrs

import (
	"errors"
	"fmt"
	"math"
	"math/rand"
	"time"
)

// SchedulerConfig represents the configuration for a Scheduler
type SchedulerConfig struct {
	Parameters        [21]float64     `json:"parameters"`
	DesiredRetention  float64        `json:"desired_retention"`
	LearningSteps     []time.Duration `json:"learning_steps"`
	RelearningSteps   []time.Duration `json:"relearning_steps"`
	MaximumInterval   int            `json:"maximum_interval"`
	EnableFuzzing     bool           `json:"enable_fuzzing"`
	FuzzRanges        []FuzzRange     `json:"fuzz_ranges"`
}

// Scheduler represents the FSRS scheduler
type Scheduler struct {
	config          *SchedulerConfig
	decay           float64
	factor          float64
	rand            *rand.Rand
}

// NewScheduler creates a new FSRS scheduler with default configuration
func NewScheduler() *Scheduler {
	config := &SchedulerConfig{
		Parameters:       DefaultParameters,
		DesiredRetention:  DefaultDesiredRetention,
		LearningSteps:    DefaultLearningSteps,
		RelearningSteps:  DefaultRelearningSteps,
		MaximumInterval:  DefaultMaximumInterval,
		EnableFuzzing:    true,
		FuzzRanges:       DefaultFuzzRanges,
	}

	return NewSchedulerWithConfig(config)
}

// NewSchedulerWithConfig creates a new FSRS scheduler with custom configuration
func NewSchedulerWithConfig(config *SchedulerConfig) *Scheduler {
	// Create a copy of the config to avoid mutation
	configCopy := *config
	configCopy.Parameters = config.Parameters

	// Validate parameters
	if err := validateParameters(&configCopy.Parameters); err != nil {
		panic(err) // Or return error, but for now match Python behavior
	}

	scheduler := &Scheduler{
		config: &configCopy,
		decay:  -configCopy.Parameters[20], // DECAY = -w[20]
		rand:   rand.New(rand.NewSource(time.Now().UnixNano())),
	}

	// Calculate FACTOR = 0.9^(1/DECAY) - 1
	scheduler.factor = math.Pow(0.9, 1/scheduler.decay) - 1

	return scheduler
}

// NewSchedulerWithParameters creates a new scheduler with custom parameters
func NewSchedulerWithParameters(parameters [21]float64) *Scheduler {
	config := &SchedulerConfig{
		Parameters:       parameters,
		DesiredRetention:  DefaultDesiredRetention,
		LearningSteps:    DefaultLearningSteps,
		RelearningSteps:  DefaultRelearningSteps,
		MaximumInterval:  DefaultMaximumInterval,
		EnableFuzzing:    true,
		FuzzRanges:       DefaultFuzzRanges,
	}

	return NewSchedulerWithConfig(config)
}

// validateParameters validates that all parameters are within bounds
func validateParameters(parameters *[21]float64) error {
	if len(parameters) != len(LowerBoundsParameters) {
		return errors.New("invalid number of parameters")
	}

	var errorMessages []string
	for i := 0; i < len(parameters); i++ {
		param := parameters[i]
		lower := LowerBoundsParameters[i]
		upper := UpperBoundsParameters[i]

		if param < lower || param > upper {
			errorMessages = append(errorMessages,
				fmt.Sprintf("parameters[%d] = %f is out of bounds: (%f, %f)", i, param, lower, upper))
		}
	}

	if len(errorMessages) > 0 {
		return errors.New("one or more parameters are out of bounds")
	}

	return nil
}

// GetCardRetrievability calculates the current probability of correctly recalling a card
func (s *Scheduler) GetCardRetrievability(card *Card, currentTime time.Time) float64 {
	if card.LastReview.IsZero() {
		return 0
	}

	elapsedDays := float64(currentTime.Sub(card.LastReview).Hours() / 24)
	if elapsedDays < 0 {
		elapsedDays = 0
	}

	return math.Pow(1+s.factor*elapsedDays/card.Stability, s.decay)
}

// GetConfig returns the scheduler configuration
func (s *Scheduler) GetConfig() *SchedulerConfig {
	return s.config
}

// SetConfig updates the scheduler configuration
func (s *Scheduler) SetConfig(config *SchedulerConfig) error {
	if err := validateParameters(&config.Parameters); err != nil {
		return err
	}

	s.config = config
	s.decay = -config.Parameters[20]
	s.factor = math.Pow(0.9, 1/s.decay) - 1

	return nil
}

// clampDifficulty ensures difficulty is within valid bounds
func (s *Scheduler) clampDifficulty(difficulty float64) float64 {
	if difficulty < MinDifficulty {
		return MinDifficulty
	}
	if difficulty > MaxDifficulty {
		return MaxDifficulty
	}
	return difficulty
}

// clampStability ensures stability is within valid bounds
func (s *Scheduler) clampStability(stability float64) float64 {
	if stability < StabilityMin {
		return StabilityMin
	}
	return stability
}

// initialStability calculates the initial stability based on rating
func (s *Scheduler) initialStability(rating Rating) float64 {
	stability := s.config.Parameters[rating-1]
	return s.clampStability(stability)
}

// initialDifficulty calculates the initial difficulty based on rating
func (s *Scheduler) initialDifficulty(rating Rating, clamp bool) float64 {
	difficulty := s.config.Parameters[4] - math.Exp(s.config.Parameters[5]*float64(rating-1)) + 1
	if clamp {
		difficulty = s.clampDifficulty(difficulty)
	}
	return difficulty
}

// nextInterval calculates the next review interval in days
func (s *Scheduler) nextInterval(stability float64) int {
	nextInterval := (stability / s.factor) * (math.Pow(s.config.DesiredRetention, 1/s.decay) - 1)
	nextInterval = math.Round(nextInterval)
	nextInterval = math.Max(nextInterval, 1) // at least 1 day
	nextInterval = math.Min(nextInterval, float64(s.config.MaximumInterval))
	return int(nextInterval)
}

// shortTermStability calculates stability update for short-term reviews
func (s *Scheduler) shortTermStability(stability float64, rating Rating) float64 {
	increase := math.Exp(s.config.Parameters[17] * (float64(rating-3) + s.config.Parameters[18]) * math.Pow(stability, -s.config.Parameters[19]))

	if rating == RatingGood || rating == RatingEasy {
		increase = math.Max(increase, 1.0)
	}

	newStability := stability * increase
	return s.clampStability(newStability)
}

// nextDifficulty calculates the next difficulty with mean reversion
func (s *Scheduler) nextDifficulty(difficulty float64, rating Rating) float64 {
	linearDamping := func(deltaDifficulty, difficulty float64) float64 {
		return (10.0 - difficulty) * deltaDifficulty / 9.0
	}

	meanReversion := func(arg1, arg2 float64) float64 {
		return s.config.Parameters[7]*arg1 + (1-s.config.Parameters[7])*arg2
	}

	arg1 := s.initialDifficulty(RatingEasy, false)
	deltaDifficulty := -s.config.Parameters[6] * float64(rating-3)
	arg2 := difficulty + linearDamping(deltaDifficulty, difficulty)

	nextDifficulty := meanReversion(arg1, arg2)
	return s.clampDifficulty(nextDifficulty)
}

// nextStability calculates the next stability based on current state and rating
func (s *Scheduler) nextStability(difficulty, stability, retrievability float64, rating Rating) float64 {
	var nextStability float64

	if rating == RatingAgain {
		nextStability = s.nextForgetStability(difficulty, stability, retrievability)
	} else {
		nextStability = s.nextRecallStability(difficulty, stability, retrievability, rating)
	}

	return s.clampStability(nextStability)
}

// nextForgetStability calculates stability after forgetting (Again rating)
func (s *Scheduler) nextForgetStability(difficulty, stability, retrievability float64) float64 {
	longTerm := s.config.Parameters[11] * math.Pow(difficulty, -s.config.Parameters[12]) *
		(math.Pow(stability+1, s.config.Parameters[13]) - 1) *
		math.Exp((1-retrievability)*s.config.Parameters[14])

	shortTerm := stability / math.Exp(s.config.Parameters[17]*s.config.Parameters[18])

	return math.Min(longTerm, shortTerm)
}

// nextRecallStability calculates stability after successful recall
func (s *Scheduler) nextRecallStability(difficulty, stability, retrievability float64, rating Rating) float64 {
	hardPenalty := 1.0
	if rating == RatingHard {
		hardPenalty = s.config.Parameters[15]
	}

	easyBonus := 1.0
	if rating == RatingEasy {
		easyBonus = s.config.Parameters[16]
	}

	return stability * (1 + math.Exp(s.config.Parameters[8])*
		(11-difficulty)*
		math.Pow(stability, -s.config.Parameters[9])*
		(math.Exp((1-retrievability)*s.config.Parameters[10])-1)*
		hardPenalty*easyBonus)
}

// getFuzzedInterval applies random fuzzing to an interval
func (s *Scheduler) getFuzzedInterval(interval time.Duration) time.Duration {
	intervalDays := interval.Hours() / 24

	if intervalDays < 2.5 {
		return interval
	}

	minIvl, maxIvl := s.getFuzzRange(intervalDays)

	fuzzedDays := s.rand.Float64()*(maxIvl-minIvl+1) + minIvl
	fuzzedDays = math.Round(fuzzedDays)
	fuzzedDays = math.Min(fuzzedDays, float64(s.config.MaximumInterval))

	return time.Duration(fuzzedDays) * 24 * time.Hour
}

// getFuzzRange calculates the valid fuzzing range for an interval
func (s *Scheduler) getFuzzRange(intervalDays float64) (float64, float64) {
	delta := 1.0
	for _, fr := range s.config.FuzzRanges {
		delta += fr.Factor * math.Max(math.Min(intervalDays, fr.End)-fr.Start, 0.0)
	}

	minIvl := math.Round(intervalDays - delta)
	maxIvl := math.Round(intervalDays + delta)

	minIvl = math.Max(minIvl, 2)
	maxIvl = math.Min(maxIvl, float64(s.config.MaximumInterval))
	minIvl = math.Min(minIvl, maxIvl)

	return minIvl, maxIvl
}

// ReviewCard reviews a card with a given rating and returns the updated card and review log
func (s *Scheduler) ReviewCard(card *Card, rating Rating, reviewTime time.Time, reviewDuration *int) (*Card, *ReviewLog, error) {
	if !reviewTime.IsZero() && reviewTime.Location() != time.UTC {
		return nil, nil, errors.New("datetime must be in UTC")
	}

	// Create a copy of the card to avoid modifying the original
	cardCopy := *card
	cardCopy = *(&cardCopy) // Ensure we have a proper copy

	if reviewTime.IsZero() {
		reviewTime = time.Now().UTC()
	}

	// Calculate days since last review
	var daysSinceLastReview float64
	if !cardCopy.LastReview.IsZero() {
		daysSinceLastReview = reviewTime.Sub(cardCopy.LastReview).Hours() / 24
	}

	var nextInterval time.Duration

	switch cardCopy.State {
	case StateLearning:
		// Update stability and difficulty
		if cardCopy.Stability == 0 || cardCopy.Difficulty == 0 {
			cardCopy.Stability = s.initialStability(rating)
			cardCopy.Difficulty = s.initialDifficulty(rating, true)
		} else if daysSinceLastReview < 1 {
			cardCopy.Stability = s.shortTermStability(cardCopy.Stability, rating)
			cardCopy.Difficulty = s.nextDifficulty(cardCopy.Difficulty, rating)
		} else {
			retrievability := s.GetCardRetrievability(&cardCopy, reviewTime)
			cardCopy.Stability = s.nextStability(cardCopy.Difficulty, cardCopy.Stability, retrievability, rating)
			cardCopy.Difficulty = s.nextDifficulty(cardCopy.Difficulty, rating)
		}

		// Calculate next interval
		if len(s.config.LearningSteps) == 0 || (cardCopy.Step >= len(s.config.LearningSteps) && (rating == RatingHard || rating == RatingGood || rating == RatingEasy)) {
			// Graduate to Review state
			cardCopy.State = StateReview
			cardCopy.Step = 0
			nextIntervalDays := s.nextInterval(cardCopy.Stability)
			nextInterval = time.Duration(nextIntervalDays) * 24 * time.Hour
		} else {
			switch rating {
			case RatingAgain:
				cardCopy.Step = 0
				nextInterval = s.config.LearningSteps[cardCopy.Step]
			case RatingHard:
				if cardCopy.Step == 0 && len(s.config.LearningSteps) == 1 {
					nextInterval = time.Duration(float64(s.config.LearningSteps[0].Nanoseconds()) * 1.5)
				} else if cardCopy.Step == 0 && len(s.config.LearningSteps) >= 2 {
					nextInterval = time.Duration((float64(s.config.LearningSteps[0].Nanoseconds()) + float64(s.config.LearningSteps[1].Nanoseconds())) / 2)
				} else {
					nextInterval = s.config.LearningSteps[cardCopy.Step]
				}
			case RatingGood:
				if cardCopy.Step+1 == len(s.config.LearningSteps) {
					// Graduate to Review state
					cardCopy.State = StateReview
					cardCopy.Step = 0
					nextIntervalDays := s.nextInterval(cardCopy.Stability)
					nextInterval = time.Duration(nextIntervalDays) * 24 * time.Hour
				} else {
					cardCopy.Step++
					nextInterval = s.config.LearningSteps[cardCopy.Step]
				}
			case RatingEasy:
				// Graduate to Review state
				cardCopy.State = StateReview
				cardCopy.Step = 0
				nextIntervalDays := s.nextInterval(cardCopy.Stability)
				nextInterval = time.Duration(nextIntervalDays) * 24 * time.Hour
			}
		}

	case StateReview:
		// Update stability and difficulty
		if daysSinceLastReview < 1 {
			cardCopy.Stability = s.shortTermStability(cardCopy.Stability, rating)
		} else {
			retrievability := s.GetCardRetrievability(&cardCopy, reviewTime)
			cardCopy.Stability = s.nextStability(cardCopy.Difficulty, cardCopy.Stability, retrievability, rating)
		}
		cardCopy.Difficulty = s.nextDifficulty(cardCopy.Difficulty, rating)

		// Calculate next interval
		switch rating {
		case RatingAgain:
			if len(s.config.RelearningSteps) == 0 {
				nextIntervalDays := s.nextInterval(cardCopy.Stability)
				nextInterval = time.Duration(nextIntervalDays) * 24 * time.Hour
			} else {
				cardCopy.State = StateRelearning
				cardCopy.Step = 0
				nextInterval = s.config.RelearningSteps[cardCopy.Step]
			}
		case RatingHard, RatingGood, RatingEasy:
			nextIntervalDays := s.nextInterval(cardCopy.Stability)
			nextInterval = time.Duration(nextIntervalDays) * 24 * time.Hour
		}

	case StateRelearning:
		// Update stability and difficulty
		if daysSinceLastReview < 1 {
			cardCopy.Stability = s.shortTermStability(cardCopy.Stability, rating)
			cardCopy.Difficulty = s.nextDifficulty(cardCopy.Difficulty, rating)
		} else {
			retrievability := s.GetCardRetrievability(&cardCopy, reviewTime)
			cardCopy.Stability = s.nextStability(cardCopy.Difficulty, cardCopy.Stability, retrievability, rating)
			cardCopy.Difficulty = s.nextDifficulty(cardCopy.Difficulty, rating)
		}

		// Calculate next interval
		if len(s.config.RelearningSteps) == 0 || (cardCopy.Step >= len(s.config.RelearningSteps) && (rating == RatingHard || rating == RatingGood || rating == RatingEasy)) {
			// Graduate to Review state
			cardCopy.State = StateReview
			cardCopy.Step = 0
			nextIntervalDays := s.nextInterval(cardCopy.Stability)
			nextInterval = time.Duration(nextIntervalDays) * 24 * time.Hour
		} else {
			switch rating {
			case RatingAgain:
				cardCopy.Step = 0
				nextInterval = s.config.RelearningSteps[cardCopy.Step]
			case RatingHard:
				if cardCopy.Step == 0 && len(s.config.RelearningSteps) == 1 {
					nextInterval = time.Duration(float64(s.config.RelearningSteps[0].Nanoseconds()) * 1.5)
				} else if cardCopy.Step == 0 && len(s.config.RelearningSteps) >= 2 {
					nextInterval = time.Duration((float64(s.config.RelearningSteps[0].Nanoseconds()) + float64(s.config.RelearningSteps[1].Nanoseconds())) / 2)
				} else {
					nextInterval = s.config.RelearningSteps[cardCopy.Step]
				}
			case RatingGood:
				if cardCopy.Step+1 == len(s.config.RelearningSteps) {
					// Graduate to Review state
					cardCopy.State = StateReview
					cardCopy.Step = 0
					nextIntervalDays := s.nextInterval(cardCopy.Stability)
					nextInterval = time.Duration(nextIntervalDays) * 24 * time.Hour
				} else {
					cardCopy.Step++
					nextInterval = s.config.RelearningSteps[cardCopy.Step]
				}
			case RatingEasy:
				// Graduate to Review state
				cardCopy.State = StateReview
				cardCopy.Step = 0
				nextIntervalDays := s.nextInterval(cardCopy.Stability)
				nextInterval = time.Duration(nextIntervalDays) * 24 * time.Hour
			}
		}
	}

	// Apply fuzzing for Review state cards
	if s.config.EnableFuzzing && cardCopy.State == StateReview {
		nextInterval = s.getFuzzedInterval(nextInterval)
	}

	// Update card
	cardCopy.Due = reviewTime.Add(nextInterval)
	cardCopy.LastReview = reviewTime

	// Create review log
	reviewLog := NewReviewLog(cardCopy.CardID, rating, reviewTime, reviewDuration)

	return &cardCopy, reviewLog, nil
}

// ToDict converts the scheduler to a JSON-serializable dictionary
func (s *Scheduler) ToDict() *SchedulerConfig {
	// Convert learning steps to seconds
	learningStepsSeconds := make([]int, len(s.config.LearningSteps))
	for i, step := range s.config.LearningSteps {
		learningStepsSeconds[i] = int(step.Seconds())
	}

	// Convert relearning steps to seconds
	relearningStepsSeconds := make([]int, len(s.config.RelearningSteps))
	for i, step := range s.config.RelearningSteps {
		relearningStepsSeconds[i] = int(step.Seconds())
	}

	return &SchedulerConfig{
		Parameters:       s.config.Parameters,
		DesiredRetention: s.config.DesiredRetention,
		LearningSteps:    s.config.LearningSteps, // Keep as duration for internal use
		RelearningSteps:  s.config.RelearningSteps,
		MaximumInterval:  s.config.MaximumInterval,
		EnableFuzzing:    s.config.EnableFuzzing,
		FuzzRanges:       s.config.FuzzRanges,
	}
}

// SchedulerConfigDict represents the JSON-serializable form of SchedulerConfig
type SchedulerConfigDict struct {
	Parameters        []float64  `json:"parameters"`
	DesiredRetention  float64    `json:"desired_retention"`
	LearningSteps     []int      `json:"learning_steps"`
	RelearningSteps   []int      `json:"relearning_steps"`
	MaximumInterval   int        `json:"maximum_interval"`
	EnableFuzzing     bool       `json:"enable_fuzzing"`
	FuzzRanges        []FuzzRange `json:"fuzz_ranges"`
}

// ToJSONDict converts the scheduler to a JSON-serializable dictionary with seconds
func (s *Scheduler) ToJSONDict() *SchedulerConfigDict {
	// Convert learning steps to seconds
	learningStepsSeconds := make([]int, len(s.config.LearningSteps))
	for i, step := range s.config.LearningSteps {
		learningStepsSeconds[i] = int(step.Seconds())
	}

	// Convert relearning steps to seconds
	relearningStepsSeconds := make([]int, len(s.config.RelearningSteps))
	for i, step := range s.config.RelearningSteps {
		relearningStepsSeconds[i] = int(step.Seconds())
	}

	return &SchedulerConfigDict{
		Parameters:        s.config.Parameters[:],
		DesiredRetention:  s.config.DesiredRetention,
		LearningSteps:     learningStepsSeconds,
		RelearningSteps:   relearningStepsSeconds,
		MaximumInterval:   s.config.MaximumInterval,
		EnableFuzzing:    s.config.EnableFuzzing,
		FuzzRanges:        s.config.FuzzRanges,
	}
}

// FromDict creates a scheduler from a SchedulerConfig
func (s *Scheduler) FromDict(config *SchedulerConfig) error {
	return s.SetConfig(config)
}

// FromJSONDict creates a scheduler from a SchedulerConfigDict
func (s *Scheduler) FromJSONDict(dict *SchedulerConfigDict) error {
	if len(dict.Parameters) != 21 {
		return errors.New("invalid number of parameters")
	}

	// Convert seconds back to durations
	learningSteps := make([]time.Duration, len(dict.LearningSteps))
	for i, seconds := range dict.LearningSteps {
		learningSteps[i] = time.Duration(seconds) * time.Second
	}

	relearningSteps := make([]time.Duration, len(dict.RelearningSteps))
	for i, seconds := range dict.RelearningSteps {
		relearningSteps[i] = time.Duration(seconds) * time.Second
	}

	// Convert parameters slice to array
	var paramsArray [21]float64
	copy(paramsArray[:], dict.Parameters)

	config := &SchedulerConfig{
		Parameters:       paramsArray,
		DesiredRetention:  dict.DesiredRetention,
		LearningSteps:    learningSteps,
		RelearningSteps:  relearningSteps,
		MaximumInterval:  dict.MaximumInterval,
		EnableFuzzing:    dict.EnableFuzzing,
		FuzzRanges:       dict.FuzzRanges,
	}

	return s.SetConfig(config)
}