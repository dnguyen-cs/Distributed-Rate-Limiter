package main

import (
	"fmt"
	"math"
	"time"
)

type Bucket struct {
	max_tokens int
	refill_rate int
	tokens int
	last_refilled_at time.Time
}