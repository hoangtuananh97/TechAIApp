// Changed for TechAIApp. Original: Emree - Local AI, see NOTICE.

package settings

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"localai/internal/clock"
)

// ErrInvalid means a value does not suit its key. ErrUnknown means there is no such key.
var (
	ErrInvalid = errors.New("invalid setting")
	ErrUnknown = errors.New("unknown setting")
)

// kind reads a stored or received value; def is what applies when nothing is stored.
type kind struct {
	def   any
	parse func(json.RawMessage) (any, error)
}

func read[T any](def T, ok func(T) bool) kind {
	return kind{def, func(raw json.RawMessage) (any, error) {
		var p *T // a JSON null must not pass as an empty value
		if err := json.Unmarshal(raw, &p); err != nil || p == nil || !ok(*p) {
			return nil, ErrInvalid
		}
		return *p, nil
	}}
}

func onOff(def bool) kind { return read(def, func(bool) bool { return true }) }
func number(def, low, high int) kind {
	return read(def, func(v int) bool { return v >= low && v <= high })
}
func choice(def string, others ...string) kind {
	return read(def, func(v string) bool { return v == def || slices.Contains(others, v) })
}
func text(def string) kind { return read(def, func(v string) bool { return len(v) <= 4096 }) }

// timeZone is the name of a time zone, or auto: that of the computer.
func timeZone() kind {
	return read(clock.Auto, func(v string) bool { _, err := clock.Zone(v); return err == nil })
}

// clockTime is an hour of the day, such as 17:30.
func clockTime(def string) kind {
	return read(def, func(v string) bool { at, err := time.Parse("15:04", v); return err == nil && at.Format("15:04") == v })
}

var keys = map[string]kind{
	"storage.models_folder": text(""), // empty: inside the data folder
	"files.on_existing":     choice("keep_old_version", "ask"),

	"network.offline_mode":   onOff(false),
	"updates.auto_check":     onOff(true),
	"downloads.source_order": choice("mirror_first", "hugging_face_first"),
	"models.search_enabled":  onOff(true),

	"engine.backend":             text("auto"),
	"engine.idle_unload_minutes": number(10, 1, 24*60),
	"engine.context_tokens":      choice("auto", "8k", "16k", "32k", "64k", "128k"),
	"engine.quant":               text("auto"),

	// The id of an installed model, or auto: the best one that runs well here.
	"models.chat":      text("auto"),
	"models.translate": text("auto"),
	"models.speech":    text("auto"),
	"models.ocr":       text("auto"),
	"models.embed":     text("auto"),

	"chat.compact":                 choice("auto", "manual"),
	"chat.compact_prepare_percent": number(60, 30, 90),
	"chat.compact_at_percent":      number(80, 40, 95),

	"scheduler.chat_interrupts_runs":       onOff(true),
	"scheduler.chat_hold_seconds":          number(60, 0, 3600),
	"scheduler.models_together":            onOff(false), // the speech model beside the chat model when the memory allows it
	"scheduler.lan_queue_max":              number(20, 1, 1000),
	"workflows.assistant_max_steps":        number(24, 5, 100), // uses of tools for one answer about a workflow
	"workflows.assistant_repairs":          number(3, 0, 10),   // how often it may mend its own draft before it gives up
	"workflows.keep_gb":                    number(5, 1, 500),  // room for results that can be used again
	"power.pause_on_battery_below_percent": number(20, 0, 100),
	"power.cool_runs":                      onOff(true), // long work rests between its pieces
	"power.keep_awake_during_runs":         onOff(true),
	"history.keep":                         onOff(true),       // texts that were translated, texts read aloud and reports can be opened again; answers from documents always can
	"speak.keep_gb":                        number(2, 1, 500), // room for what was read aloud; of older readings only the words stay
	"knowledge.meaning":                    onOff(true),       // it only begins once a model for it is installed
	"knowledge.file_mb":                    number(20, 1, 50), // of one document in a set; the readers take no more than 50
	"knowledge.documents":                  number(100, 1, 500),
	"knowledge.document_pieces":            number(2000, 100, 20_000), // about three to a page
	"knowledge.set_pieces":                 number(10_000, 100, 100_000),
	"knowledge.vectors":                    number(20_000, 100, 100_000), // pieces of all sets that are found by what they mean
	"disk.min_free_gb":                     number(2, 1, 500),

	"speech.keep_audio_after_transcription": choice("ask", "keep", "delete"),
	"tts.model":                             text("auto"),
	"tts.voice":                             text("Minh Quân"),
	"tts.speed":                             choice("normal", "slow", "fast"),

	"proofread.max_length_change_percent": number(20, 5, 100),
	"translate.bilingual_layout":          choice("below", "columns"),
	"images.output_grant":                 text(""), // empty: the work folder
	"fashion.rejected_keep_days":          number(7, 0, 365),
	"fashion.video_model":                 text("auto"),
	"fashion.h3_terms":                    onOff(false), // the person has accepted the terms of MiniMax H3

	"bots.persona_max_tokens": number(600, 100, 4000),
	"agent.max_steps":         number(0, 0, 100), // uses of tools for one answer; 0 follows the window of the model
	"agent.tool_timeout_s":    number(60, 5, 3600),

	"lan.enabled":          onOff(false),
	"lan.port":             number(0, 0, 65535), // 0: chosen when first switched on
	"lan.allow_plain_http": onOff(false),
	"lan.announce_mdns":    onOff(false),
	"connectors.enabled":   onOff(false),

	"news.auto_update": onOff(false), // without it websites are only opened when the person asks for it
	"news.every_hours": number(3, 1, 24),
	"news.keep_days":   number(31, 1, 90), // enough for the best of a month
	"news.pictures":    onOff(true),       // they come from the websites that are followed, when the person looks at an article

	"voice.ready": onOff(false), // the microphone stays open on the pages where a person can speak; only they may switch it on

	"daily.auto_report":   onOff(true), // a report is written at the end of each day on which there was work
	"daily.report_at":     clockTime("17:30"),
	"daily.keep_days":     number(365, 7, 3650), // tasks that are done, and reports
	"daily.notify":        onOff(false),         // the system asks the person the first time it is switched on
	"daily.notify_asked":  onOff(false),         // the app offers it once
	"daily.morning_at":    clockTime("08:30"),
	"daily.notify_before": number(15, 0, 120), // minutes

	"web.enabled":         onOff(true), // offers the web to the assistants; nothing is sent before the person allows it in a conversation
	"web.on_in_new_chats": onOff(false),
	"web.unknown_sites":   choice("ask", "refuse"),
	"web.page_size":       choice("auto", "short", "long"),
	"web.source":          choice("auto", "tavily", "exa", "duckduckgo", "brave"),
	"web.explained":       onOff(false), // the person has read once what the globe means

	"app.language": choice("vi", "en"), // of everything the app says
	"app.timezone": timeZone(),
	"app.welcomed": onOff(false), // the first steps were finished, with a model to chat with

	"ui.theme":         choice("system", "light", "dark"),
	"ui.show_advanced": onOff(false),
}

func lookup(key string) (kind, error) {
	k, ok := keys[key]
	if !ok {
		return kind{}, fmt.Errorf("%w: %s", ErrUnknown, key)
	}
	return k, nil
}
