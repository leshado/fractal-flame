package concurrency

import (
	"math/rand"
)

const workerSeedStride int64 = 6364136223846793005

func NewWorkerRNG(globalSeed int64, workerID int) *rand.Rand {
	seed := MixSeed(globalSeed + int64(workerID+1)*workerSeedStride)
	return rand.New(rand.NewSource(seed))
}

func MixSeed(value int64) int64 {
	result := uint64(value) + 0x9E3779B97F4A7C15
	result = (result ^ (result >> 30)) * 0xBF58476D1CE4E5B9
	result = (result ^ (result >> 27)) * 0x94D049BB133111EB
	result = result ^ (result >> 31)
	return int64(result)
}
