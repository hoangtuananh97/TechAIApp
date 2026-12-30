package models

import (
	"localai/internal/catalogue"
	"localai/internal/fit"
	"localai/internal/llm"
)

// finderRAM is the main memory in GiB from which a model of each tier is suggested for finding text by its meaning. All of them are small enough to run
// almost anywhere, but they stay loaded beside the model that answers, and reading all documents takes the larger ones much longer.
// Below the first one words have to do. The figures are starting values until machines have been measured.
var finderRAM = map[int]int64{1: 8, 2: 16, 3: 32}

// finderTier is the highest tier for a machine. One that is sold with 16 GB reports a little less.
func finderTier(ram int64) (tier int) {
	for t, least := range finderRAM {
		if ram >= least*fit.GiB*9/10 {
			tier = max(tier, t)
		}
	}
	return tier
}

// finder picks the model that finds text by its meaning. Without files it is the one to suggest, or nil when this machine should do without.
// Otherwise it is the best of the installed ones, by the same rule, or the lightest when all are more than would be suggested.
func (h *Hub) finder(m fit.Machine, files map[string]string) *catalogue.Model {
	most := finderTier(m.RAM.Total)
	var best, lightest *catalogue.Model
	for i, list := 0, h.o.List(); i < len(list.Models); i++ {
		md := &list.Models[i]
		if !serves(md, llm.Embed) || files != nil && files[md.ID] == "" {
			continue
		}
		if files == nil && (!md.Downloadable() || md.Status == catalogue.Listed || h.rules.AutoContext(m, figures(*md), fit.Ask{}).Status == fit.Locked) {
			continue
		}
		if tier := md.Quality.Tier; tier <= most && (best == nil || tier > best.Quality.Tier) {
			best = md
		}
		if lightest == nil || md.Size() < lightest.Size() {
			lightest = md
		}
	}
	if best == nil && files != nil {
		return lightest
	}
	return best
}

// Prefix is what a model for finding text by its meaning wants in front of a question and of a text.
func (h *Hub) Prefix(id string) catalogue.Prefix {
	if md := h.o.List().Find(id); md != nil {
		return md.Prefix
	}
	return catalogue.Prefix{}
}
