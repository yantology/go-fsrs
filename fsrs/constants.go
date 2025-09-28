package fsrs

import (
	"math"
	"time"
)

// Default FSRS parameters from the Python implementation
var DefaultParameters = [21]float64{
	0.212,   // w[0]
	1.2931,  // w[1]
	2.3065,  // w[2]
	8.2956,  // w[3]
	6.4133,  // w[4]
	0.8334,  // w[5]
	3.0194,  // w[6]
	0.001,   // w[7]
	1.8722,  // w[8]
	0.1666,  // w[9]
	0.796,   // w[10]
	1.4835,  // w[11]
	0.0614,  // w[12]
	0.2629,  // w[13]
	1.6483,  // w[14]
	0.6014,  // w[15]
	1.8729,  // w[16]
	0.5425,  // w[17]
	0.0912,  // w[18]
	0.0658,  // w[19]
	0.1542,  // w[20] (DECAY)
}

// Lower bounds for FSRS parameters
var LowerBoundsParameters = [21]float64{
	0.001, // stability min
	0.001, // stability min
	0.001, // stability min
	0.001, // stability min
	1.0,   // difficulty min
	0.001, // stability min
	0.001, // stability min
	0.001, // stability min
	0.0,   // no bound
	0.0,   // no bound
	0.001, // stability min
	0.001, // stability min
	0.001, // stability min
	0.001, // stability min
	0.0,   // no bound
	0.0,   // no bound
	1.0,   // stability min
	0.0,   // no bound
	0.0,   // no bound
	0.0,   // no bound
	0.1,   // decay min
}

// Upper bounds for FSRS parameters
var UpperBoundsParameters = [21]float64{
	100.0, // initial stability max
	100.0, // initial stability max
	100.0, // initial stability max
	100.0, // initial stability max
	10.0,  // difficulty max
	4.0,   // stability max
	4.0,   // stability max
	0.75,  // stability max
	4.5,   // stability max
	0.8,   // stability max
	3.5,   // stability max
	5.0,   // stability max
	0.25,  // stability max
	0.9,   // stability max
	4.0,   // stability max
	1.0,   // stability max
	6.0,   // stability max
	2.0,   // stability max
	2.0,   // stability max
	0.8,   // stability max
	0.8,   // decay max
}

// Constants
const (
	StabilityMin      float64 = 0.001
	InitialStabilityMax float64 = 100.0
	MinDifficulty      float64 = 1.0
	MaxDifficulty      float64 = 10.0
	FSRSDefaultDecay   float64 = 0.1542
	DefaultDesiredRetention float64 = 0.9
	DefaultMaximumInterval   int     = 36500 // days
)

// FuzzRange defines a range for interval fuzzing
type FuzzRange struct {
	Start  float64
	End    float64
	Factor float64
}

// Default fuzz ranges based on the Python implementation
var DefaultFuzzRanges = []FuzzRange{
	{Start: 2.5, End: 7.0, Factor: 0.15},
	{Start: 7.0, End: 20.0, Factor: 0.10},
	{Start: 20.0, End: math.Inf(1), Factor: 0.05},
}

// Default learning steps
var DefaultLearningSteps = []time.Duration{
	time.Minute,      // 1 minute
	10 * time.Minute,  // 10 minutes
}

// Default relearning steps
var DefaultRelearningSteps = []time.Duration{
	10 * time.Minute, // 10 minutes
}