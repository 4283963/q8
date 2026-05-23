package simsrv

import (
	"math"
	"math/rand"
	"runtime"
	"sync"
	"time"

	"sandbox/battle"
)

type BatchRequest struct {
	A           battle.Attributes   `json:"a"`
	B           battle.Attributes   `json:"b"`
	Config      battle.BattleConfig `json:"config"`
	Iterations  int                 `json:"iterations"`
	Concurrency int                 `json:"concurrency"`
	HPBucket    int                 `json:"hp_bucket"`
	TimeBucket  float64             `json:"time_bucket"`
}

type BatchResult struct {
	Total      int       `json:"total"`
	DurationMs int64     `json:"duration_ms"`
	AWins      int       `json:"a_wins"`
	BWins      int       `json:"b_wins"`
	Draws      int       `json:"draws"`
	AWinsRate  float64   `json:"a_wins_rate"`
	BWinsRate  float64   `json:"b_wins_rate"`
	DrawsRate  float64   `json:"draws_rate"`
	AHPHist    []int     `json:"a_hp_hist"`
	BHPHist    []int     `json:"b_hp_hist"`
	AHPLabels  []float64 `json:"a_hp_labels"`
	BHPLabels  []float64 `json:"b_hp_labels"`
	TimeHist   []int     `json:"time_hist"`
	TimeLabels []float64 `json:"time_labels"`
	RoundsAvg  float64   `json:"rounds_avg"`
	TimeAvg    float64   `json:"time_avg"`
	ADealtAvg  float64   `json:"a_dealt_avg"`
	BDealtAvg  float64   `json:"b_dealt_avg"`
}

type partialResult struct {
	hpBucket    int
	timeBucket  float64
	aHP         []int
	bHP         []int
	timeBuckets map[int]int
	maxTimeIdx  int

	total int
	aWins int
	bWins int
	draws int

	roundsSum float64
	timeSum   float64
	aDealtSum float64
	bDealtSum float64
}

func newPartialResult(hpBucket int, timeBucket float64) *partialResult {
	return &partialResult{
		hpBucket:    hpBucket,
		timeBucket:  timeBucket,
		aHP:         make([]int, hpBucket),
		bHP:         make([]int, hpBucket),
		timeBuckets: make(map[int]int),
	}
}

func Run(req BatchRequest) *BatchResult {
	if req.Iterations <= 0 {
		req.Iterations = 100000
	}
	if req.Concurrency <= 0 {
		req.Concurrency = runtime.NumCPU()
	}
	if req.HPBucket <= 0 {
		req.HPBucket = 10
	}
	if req.TimeBucket <= 0 {
		req.TimeBucket = 0.5
	}

	start := time.Now()
	workers := req.Concurrency
	perWorker := req.Iterations / workers
	rem := req.Iterations - perWorker*workers

	jobs := make(chan int, workers)
	results := make(chan *partialResult, workers)

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(seed int64) {
			defer wg.Done()
			rng := rand.New(rand.NewSource(seed))
			pr := newPartialResult(req.HPBucket, req.TimeBucket)
			for n := range jobs {
				for i := 0; i < n; i++ {
					a := battle.NewFighter(req.A)
					b := battle.NewFighter(req.B)
					res := battle.Resolve(a, b, req.Config, rng)
					pr.total++
					switch res.Winner {
					case "A":
						pr.aWins++
					case "B":
						pr.bWins++
					default:
						pr.draws++
					}
					pr.roundsSum += float64(res.Round)
					pr.timeSum += res.Time
					pr.aDealtSum += res.ADealt
					pr.bDealtSum += res.BDealt
					bucketHP(pr.aHP, req.HPBucket, res.AHpRatio)
					bucketHP(pr.bHP, req.HPBucket, res.BHpRatio)
					idx := int(res.Time / req.TimeBucket)
					pr.timeBuckets[idx]++
					if idx > pr.maxTimeIdx {
						pr.maxTimeIdx = idx
					}
				}
			}
			results <- pr
		}(time.Now().UnixNano() + int64(w)*101)
	}

	for w := 0; w < workers; w++ {
		n := perWorker
		if w < rem {
			n++
		}
		jobs <- n
	}
	close(jobs)

	go func() {
		wg.Wait()
		close(results)
	}()

	final := &BatchResult{
		AHPHist: make([]int, req.HPBucket),
		BHPHist: make([]int, req.HPBucket),
	}
	timeBuckets := make(map[int]int)
	maxTimeIdx := 0

	for pr := range results {
		final.AWins += pr.aWins
		final.BWins += pr.bWins
		final.Draws += pr.draws
		final.RoundsAvg += pr.roundsSum
		final.TimeAvg += pr.timeSum
		final.ADealtAvg += pr.aDealtSum
		final.BDealtAvg += pr.bDealtSum
		final.Total += pr.total

		for i, v := range pr.aHP {
			final.AHPHist[i] += v
		}
		for i, v := range pr.bHP {
			final.BHPHist[i] += v
		}
		for k, v := range pr.timeBuckets {
			timeBuckets[k] += v
			if k > maxTimeIdx {
				maxTimeIdx = k
			}
		}
	}

	final.TimeHist = make([]int, 0, len(timeBuckets))
	final.TimeLabels = make([]float64, 0, len(timeBuckets))
	for k := 0; k <= maxTimeIdx; k++ {
		v, ok := timeBuckets[k]
		if !ok || v <= 0 {
			continue
		}
		final.TimeHist = append(final.TimeHist, v)
		final.TimeLabels = append(final.TimeLabels, float64(k)*req.TimeBucket+req.TimeBucket/2)
	}

	total := float64(final.Total)
	if total > 0 {
		final.AWinsRate = float64(final.AWins) / total
		final.BWinsRate = float64(final.BWins) / total
		final.DrawsRate = float64(final.Draws) / total
		final.RoundsAvg /= total
		final.TimeAvg /= total
		final.ADealtAvg /= total
		final.BDealtAvg /= total
	}
	final.AHPLabels = buildLabels(req.HPBucket)
	final.BHPLabels = buildLabels(req.HPBucket)
	final.DurationMs = time.Since(start).Milliseconds()
	return final
}

func bucketHP(arr []int, buckets int, ratio float64) {
	if ratio < 0 {
		ratio = 0
	}
	if ratio >= 1 {
		arr[buckets-1]++
		return
	}
	idx := int(ratio * float64(buckets))
	if idx >= buckets {
		idx = buckets - 1
	}
	arr[idx]++
}

func buildLabels(buckets int) []float64 {
	out := make([]float64, buckets)
	for i := 0; i < buckets; i++ {
		out[i] = float64(i+1) / float64(buckets)
	}
	return out
}

type BalanceRequest struct {
	A          battle.Attributes   `json:"a"`
	B          battle.Attributes   `json:"b"`
	Config     battle.BattleConfig `json:"config"`
	TargetRate float64             `json:"target_rate"`
	Iterations int                 `json:"iterations"`
	MaxTrials  int                 `json:"max_trials"`
	MinScale   float64             `json:"min_scale"`
	MaxScale   float64             `json:"max_scale"`
	StepPct    float64             `json:"step_pct"`
	Concurrency int                `json:"concurrency"`
}

type BalanceTrial struct {
	Scale     float64 `json:"scale"`
	DEF       float64 `json:"def"`
	AWinsRate float64 `json:"a_wins_rate"`
	Delta     float64 `json:"delta"`
	RoundsAvg float64 `json:"rounds_avg"`
	TimeAvg   float64 `json:"time_avg"`
}

type BalanceResult struct {
	BaseDEF     float64        `json:"base_def"`
	TargetRate  float64        `json:"target_rate"`
	Best        BalanceTrial   `json:"best"`
	Trials      []BalanceTrial `json:"trials"`
	TrialsCount int            `json:"trials_count"`
	DurationMs  int64          `json:"duration_ms"`
	FoundExact  bool           `json:"found_exact"`
}

func Balance(req BalanceRequest) *BalanceResult {
	if req.Iterations <= 0 {
		req.Iterations = 50000
	}
	if req.MaxTrials <= 0 {
		req.MaxTrials = 15
	}
	if req.MinScale <= 0 {
		req.MinScale = 0.1
	}
	if req.MaxScale <= 0 {
		req.MaxScale = 3.0
	}
	if req.StepPct <= 0 {
		req.StepPct = 0.01
	}
	if req.Concurrency <= 0 {
		req.Concurrency = runtime.NumCPU()
	}
	if req.TargetRate < 0 {
		req.TargetRate = 0
	}
	if req.TargetRate > 1 {
		req.TargetRate = 1
	}

	start := time.Now()
	baseDEF := req.B.DEF
	if baseDEF <= 0 {
		baseDEF = 1
	}

	lo, hi := req.MinScale, req.MaxScale
	var trials []BalanceTrial

	simulate := func(scale float64) (float64, float64, float64) {
		bAttr := req.B
		bAttr.DEF = baseDEF * scale
		simReq := BatchRequest{
			A:           req.A,
			B:           bAttr,
			Config:      req.Config,
			Iterations:  req.Iterations,
			Concurrency: req.Concurrency,
			HPBucket:    10,
			TimeBucket:  0.5,
		}
		res := Run(simReq)
		return res.AWinsRate, res.RoundsAvg, res.TimeAvg
	}

	bestDelta := 2.0
	var bestTrial BalanceTrial
	foundExact := false

	for t := 0; t < req.MaxTrials; t++ {
		mid := (lo + hi) / 2.0
		aRate, roundsAvg, timeAvg := simulate(mid)
		delta := aRate - req.TargetRate
		absDelta := math.Abs(delta)

		trial := BalanceTrial{
			Scale:     mid,
			DEF:       baseDEF * mid,
			AWinsRate: aRate,
			Delta:     delta,
			RoundsAvg: roundsAvg,
			TimeAvg:   timeAvg,
		}
		trials = append(trials, trial)

		if absDelta < bestDelta {
			bestDelta = absDelta
			bestTrial = trial
		}

		if absDelta < req.StepPct {
			foundExact = true
			break
		}

		if aRate > req.TargetRate {
			lo = mid
		} else {
			hi = mid
		}

		if hi-lo < req.StepPct {
			break
		}
	}

	return &BalanceResult{
		BaseDEF:     baseDEF,
		TargetRate:  req.TargetRate,
		Best:        bestTrial,
		Trials:      trials,
		TrialsCount: len(trials),
		DurationMs:  time.Since(start).Milliseconds(),
		FoundExact:  foundExact,
	}
}
