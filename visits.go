package main

import (
	"math"
	"os"
	"path/filepath"
	"time"
)

// halfLife is how long it takes a visit to count for half.
const halfLife = 3 * 24 * time.Hour

// faded is the score at which a pane is forgotten, about 20 days after a single visit.
const faded = 0.01

// visit says how much a pane was used.
type visit struct {
	Machine string
	Score   float64 // the visits, each counted for less as it gets older
	Last    time.Time
}

// at is the score at a later time.
func (v visit) at(now time.Time) float64 {
	return v.Score * math.Exp2(-max(0, now.Sub(v.Last).Hours())/halfLife.Hours())
}

// stateDir is where the visits are kept. The system may empty the cache's
// directory, and visits cannot be read again from Rex.
func stateDir() (string, error) {
	dir := os.Getenv("REX_SCOUT_STATE_DIR")
	if dir == "" {
		base := os.Getenv("XDG_STATE_HOME")
		if !filepath.IsAbs(base) {
			base = filepath.Join(homeDir(), ".local", "state")
		}
		dir = filepath.Join(base, "rex-scout")
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	return dir, checkPrivate(dir)
}

// loadVisits reads the visits by block. Without the file, no pane was visited.
func loadVisits(dir string) map[string]visit {
	var visits map[string]visit
	if load(filepath.Join(dir, "visits"), &visits) != nil || visits == nil {
		return map[string]visit{}
	}
	return visits
}

// rankBy puts the most visited panes first among equal matches, and the pane
// the person is in last.
func (x *Index) rankBy(visits map[string]visit, now time.Time, current string) {
	x.rank = map[string]float64{}
	for block, v := range visits {
		x.rank[block] = v.at(now)
	}
	x.rank[current] = -1
}

// recordVisits counts a visit to each of these panes. It forgets the panes that
// have faded, or that their machine no longer has.
func (x *Index) recordVisits(dir string, now time.Time, blocks ...string) error {
	machines := map[string]string{} // by block
	for _, m := range x.Machines {
		for _, p := range m.Panes {
			machines[p.Block] = m.ID
		}
	}
	visits := loadVisits(dir)
	for _, block := range blocks {
		if id, ok := machines[block]; ok {
			visits[block] = visit{id, visits[block].at(now) + 1, now}
		}
	}
	for block, v := range visits {
		_, answered := x.seen[v.Machine]
		_, open := machines[block]
		if answered && !open || v.at(now) < faded {
			delete(visits, block)
		}
	}
	return save(dir, "visits", visits)
}
