package news

import (
	"cmp"
	"context"
	"math"
	"slices"
	"strings"
	"time"
)

// Period is the time whose most important articles are wanted, back from now.
type Period string

const (
	Day   Period = "day"   // 24 hours
	Week  Period = "week"  // 7 days: out of the best of each day
	Month Period = "month" // 30 days: out of the best of each week
)

const (
	day        = 24 * time.Hour
	week       = 7 * day
	month      = 30 * day
	bestOfDay  = 10 // stories that a day gives to its week
	bestOfWeek = 20 // and a week to its month
	mostRanked = 30_000
	inARow     = 2 // articles with a level, as long as there is other news

	sameStory = 72 * time.Hour // articles further apart are about different things
	rareShare = 0.012          // a word in more of the articles than this tells no story
	leastLike = 0.4            // how much of each title the other article has
	mostLike  = 0.55           // the same for the one that has more
)

// Also is another article about the same thing.
type Also struct {
	ID   int64  `json:"id"`
	Site string `json:"site"`
}

// Top returns the most important articles of a time, the most important one first. Articles of several websites about one thing stand once.
func (d *Desk) Top(ctx context.Context, f Filter, p Period, most int) (View, error) {
	v, items, err := d.ranked(ctx, f, p)
	if err != nil {
		return v, err
	}
	v.More = len(items) > most
	v.Items = items[:min(len(items), most)]
	return v, nil
}

func (d *Desk) ranked(ctx context.Context, f Filter, p Period) (View, []Item, error) {
	v, err := d.View(ctx, Filter{}, mostRanked)
	if err != nil {
		return v, nil, err
	}
	now := d.o.Now()
	length := map[Period]time.Duration{Week: week, Month: month}[p]
	v.count(now.Add(-max(length, day)))
	// Which websites tell a story depends neither on the day nor on what the person looks at.
	o := order{}
	for _, story := range read(v.Items).stories(v.Items) {
		for _, i := range story {
			o[i.ID] = story
		}
	}
	if f != (Filter{}) {
		some, err := d.View(ctx, f, mostRanked)
		if err != nil {
			return v, nil, err
		}
		// What came in since then has no story yet. It is in the next list, which is asked for when the update ends.
		v.Items = slices.DeleteFunc(some.Items, func(i Item) bool { return o[i.ID] == nil })
	}
	ofDay := func(n int) []Item {
		to := now.Add(-time.Duration(n) * day)
		return o.rank(slices.DeleteFunc(slices.Clone(v.Items), func(i Item) bool { return n > 0 && i.At.After(to) || !i.At.After(to.Add(-day)) }))
	}
	ofWeek := func(n int) []Item {
		var all []Item
		for k := 7 * n; k < 7*n+7 && time.Duration(k)*day < month; k++ {
			all = append(all, first(ofDay(k), bestOfDay)...)
		}
		return o.rank(all)
	}
	switch p {
	case Week:
		return v, ofWeek(0), nil
	case Month:
		var all []Item
		for n := 0; time.Duration(n)*week < month; n++ {
			all = append(all, first(ofWeek(n), bestOfWeek)...)
		}
		return v, o.rank(all), nil
	}
	return v, ofDay(0), nil
}

// count makes the numbers of articles that were not seen fit the time that is shown.
func (v *View) count(since time.Time) {
	v.Unseen = 0
	n := map[string]int{}
	for _, i := range v.Items {
		if i.Seen || !i.At.After(since) {
			continue
		}
		v.Unseen++
		for _, s := range i.Sites {
			n["s"+s]++
		}
		for _, t := range i.Topics {
			n["t"+t]++
		}
	}
	for k := range v.Sites {
		v.Sites[k].Unseen = n["s"+v.Sites[k].Name]
	}
	for k := range v.Topics {
		v.Topics[k].Unseen = n["t"+v.Topics[k].Name]
	}
}

func first(items []Item, most int) []Item { return items[:min(len(items), most)] }

// order knows the story of each article.
type order map[int64][]Item

// rank makes one article of each story, with the others named in it, and puts those that matter most first. It may be used on its own results.
func (o order) rank(items []Item) []Item {
	lead := map[int64]Item{} // by the first article of the story
	for _, i := range items {
		story := o[i.ID][0].ID
		if other, ok := lead[story]; !ok || i.Grade.Level.step() > other.Grade.Level.step() {
			lead[story] = i
		}
	}
	out := make([]Item, 0, len(lead))
	for _, i := range items {
		if lead[o[i.ID][0].ID].ID != i.ID {
			continue
		}
		i.Also = []Also{}
		for _, other := range o[i.ID] {
			if other.ID != i.ID && len(other.Sites) > 0 {
				i.Also = append(i.Also, Also{other.ID, other.Sites[0]})
			}
		}
		out = append(out, i)
	}
	slices.SortStableFunc(out, func(a, b Item) int { return cmp.Or(cmp.Compare(worthOf(b), worthOf(a)), b.At.Compare(a.At)) })
	return mixed(out)
}

// mixed lets other news in between: there are so many flaws that are critical that they would fill the top of a list alone.
func mixed(items []Item) []Item {
	var graded, other []Item
	for _, i := range items {
		if i.Grade.Level != "" {
			graded = append(graded, i)
		} else {
			other = append(other, i)
		}
	}
	out := make([]Item, 0, len(items))
	for row := 0; len(graded)+len(other) > 0; {
		if len(other) == 0 || len(graded) > 0 && row < inARow && worthOf(graded[0]) >= worthOf(other[0]) {
			out, graded, row = append(out, graded[0]), graded[1:], row+1
		} else {
			out, other, row = append(out, other[0]), other[1:], 0
		}
	}
	return out
}

var worth = map[Level]int{Critical: 5, High: 3, Medium: 1}

// worthOf says how much an article matters. Those that are worth the same stand newest first.
func worthOf(i Item) int {
	n := worth[i.Grade.Level] + 2*min(len(i.Also), 3) + min(len(i.Topics), 2)
	if i.slight {
		n -= 2
	}
	return n
}

// article is the words of an Item.
type article struct {
	title, all map[string]bool
	weight     float64 // of the title
}

// reading knows the words of all articles that are kept. How rare a word is must not depend on a day with few articles.
type reading struct {
	articles map[int64]article
	in       map[string]int // how many articles a word stands in
}

func read(items []Item) reading {
	r := reading{make(map[int64]article, len(items)), map[string]int{}}
	for _, i := range items {
		a := article{title: wordsOf(i.Title), all: wordsOf(i.Title + " " + i.About)}
		for w := range a.all {
			r.in[w]++
		}
		r.articles[i.ID] = a
	}
	for id, a := range r.articles {
		for w := range a.title {
			a.weight += r.weigh(w)
		}
		r.articles[id] = a
	}
	return r
}

func (r reading) weigh(w string) float64 {
	return math.Log(1 + float64(len(r.articles))/float64(r.in[w]))
}

// share is how much of the title of a stands in b.
func (r reading) share(a, b article) float64 {
	var n float64
	for w := range a.title {
		if b.all[w] {
			n += r.weigh(w)
		}
	}
	return n / a.weight
}

// stories puts articles about the same thing together, at most one of each website: two of the same one are two things to read. The articles come
// newest first, and stay so in each story.
func (r reading) stories(items []Item) [][]Item {
	type pair struct {
		a, b int
		like float64
	}
	var pairs []pair
	rare := max(3, int(float64(len(r.articles))*rareShare))
	titles := map[string][]int{} // the titles a rare word stands in
	of := make([]article, len(items))
	for n, i := range items {
		of[n] = r.articles[i.ID]
		for w := range of[n].title {
			if r.in[w] <= rare {
				titles[w] = append(titles[w], n)
			}
		}
	}
	for a := range items {
		common := map[int]int{} // how many rare words the titles share
		for w := range of[a].title {
			for _, b := range titles[w] {
				if b > a {
					common[b]++
				}
			}
		}
		for b, n := range common {
			if n < 2 || items[a].At.Sub(items[b].At).Abs() > sameStory || sharesSite(items[a], items[b]) {
				continue
			}
			x, y := r.share(of[a], of[b]), r.share(of[b], of[a])
			if min(x, y) >= leastLike && max(x, y) >= mostLike {
				pairs = append(pairs, pair{a, b, x + y})
			}
		}
	}
	slices.SortFunc(pairs, func(x, y pair) int {
		return cmp.Or(cmp.Compare(y.like, x.like), cmp.Compare(x.a, y.a), cmp.Compare(x.b, y.b))
	})
	story := make([][]int, len(items)) // the one each article belongs to
	for n := range items {
		story[n] = []int{n}
	}
	for _, p := range pairs {
		a, b := story[p.a], story[p.b]
		if slices.ContainsFunc(a, func(x int) bool {
			return slices.ContainsFunc(b, func(y int) bool { return x == y || sharesSite(items[x], items[y]) })
		}) {
			continue
		}
		both := slices.Sorted(slices.Values(slices.Concat(a, b)))
		for _, n := range both {
			story[n] = both
		}
	}
	var out [][]Item
	for n := range items {
		if story[n][0] != n {
			continue // it stands with an earlier one
		}
		one := make([]Item, len(story[n]))
		for k, at := range story[n] {
			one[k] = items[at]
		}
		out = append(out, one)
	}
	return out
}

func sharesSite(a, b Item) bool {
	return strings.TrimPrefix(a.Host, "www.") == strings.TrimPrefix(b.Host, "www.") || slices.ContainsFunc(a.Sites, func(s string) bool { return slices.Contains(b.Sites, s) })
}
