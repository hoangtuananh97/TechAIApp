package chat

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"unicode"

	"localai/internal/agent"
	"localai/internal/llm"
	"localai/internal/parsers"
	"localai/internal/web"
)

const (
	fewWords    = 6    // a question with fewer words mostly goes on from the one before it
	mostLookup  = 1000 // letters
	ownLookup   = "knowledge"
	pieceShare  = 3 // the pieces of the app's own lookup take at most this part of the room
	mostGreeted = 8 // words
)

// polite are the words, as Fold leaves them, of messages that ask for nothing.
var polite = strings.Fields("chao xin hello hi hey alo cam on thanks thank you so much ok oke okay okie vang da u uh um uhm roi tot hay qua lam nhe nha a em anh chi ban minh toi bye tam biet good morning afternoon evening great nice yes sure got it hieu nhieu buoi sang trua chieu")

func greets(text string) bool {
	words := strings.FieldsFunc(parsers.Fold(text), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	return len(words) <= mostGreeted && !slices.ContainsFunc(words, func(w string) bool { return !slices.Contains(polite, w) })
}

// lookUpFor says what to look for in the knowledge sets before the last message of history is answered. It is empty when there is nothing to look for.
func lookUpFor(history []Message) string {
	last := len(history) - 1
	text := history[last].Text
	if greets(text) {
		return ""
	}
	if len(strings.Fields(text)) < fewWords {
		for i := last - 1; i >= 0; i-- {
			if history[i].Role == "user" && !greets(history[i].Text) {
				text += " " + history[i].Text
				break
			}
		}
	}
	return web.Short(text, mostLookup)
}

// lookUp lets the app look into the knowledge sets by itself, as a step like any other. Small models often answer from memory instead of looking.
func (c *Chat) lookUp(ctx context.Context, a *answer, m *Message, tools *agent.Tools, text string) (work []llm.Message, result string) {
	args, _ := json.Marshal(map[string]string{"query": text}) // a text always works
	call := llm.Call{ID: ownLookup, Name: agent.SearchKnowledge, Args: string(args)}
	result = c.step(ctx, a, m, tools, call)
	return []llm.Message{{Role: "assistant", Calls: []llm.Call{call}}, {Role: "tool", CallID: call.ID, Content: result}}, result
}

// leaveRoom takes the weakest pieces out of the first result until it takes no more than its share.
func leaveRoom(ctx context.Context, model llm.Model, prompt, work []llm.Message, ask llm.Request, room int) error {
	ask.Messages = prompt
	without, err := model.Count(ctx, ask)
	if err != nil {
		return err
	}
	for {
		ask.Messages = slices.Concat(prompt, work)
		n, err := model.Count(ctx, ask)
		if err != nil || n-without <= room/pieceShare {
			return err
		}
		less, ok := agent.Fewer(work[1].Content)
		if !ok {
			return nil
		}
		work[1].Content = less
	}
}
