package models

const (
	ProviderGemini ModelProvider = "gemini"

	// Rolling aliases (Google keeps these pointed at whatever it currently
	// serves, so they never go stale).
	//
	// GORILLA OVERRIDE 2026-07-27: these used to keep the historical ids
	// "gemini-2.5-flash" / "gemini-2.5", which named a version they had long
	// stopped serving — the id, the display name and the APIModel all
	// disagreed. That mismatch is what let a dead model reach Code Assist
	// unnoticed (the exclusion list filtered on id and never saw that
	// "gemini-2.5" was really gemini-pro-latest), and it meant a config.json
	// saying "gemini-2.5-flash" had no matching row in the model picker.
	// The id is now the APIModel. LegacyModelIDs maps the old ids forward so
	// existing configs keep working.
	GeminiFlashLatest     ModelID = "gemini-flash-latest"
	GeminiProLatest       ModelID = "gemini-pro-latest"
	GeminiFlashLiteLatest ModelID = "gemini-flash-lite-latest"

	Gemini20Flash     ModelID = "gemini-2.0-flash"
	Gemini20FlashLite ModelID = "gemini-2.0-flash-lite"

	// GORILLA OVERRIDE: models below added 2026-07-20 after verifying
	// liveness directly against the Gemini API (ListModels + a real
	// generateContent probe on each). Only models that (a) list on a live
	// key and (b) advertise generateContent are included; image/TTS/audio/
	// embedding/robotics/computer-use variants were deliberately excluded,
	// and the retired Gemini 1.5 line (gemini-1.5-flash / -pro, both HTTP
	// 404 "not found") was left out. Some of these return 429 "limit: 0"
	// on a free-tier key — that is a quota/billing gate, not a dead model;
	// the model itself is alive and works once the key has quota.
	Gemini36Flash     ModelID = "gemini-3.6-flash"
	Gemini35FlashLite ModelID = "gemini-3.5-flash-lite"
	Gemini35Flash     ModelID = "gemini-3.5-flash"
	Gemini3Pro        ModelID = "gemini-3-pro-preview"
	Gemini31Pro       ModelID = "gemini-3.1-pro-preview"
	Gemini31FlashLite ModelID = "gemini-3.1-flash-lite"
	Gemini3Flash      ModelID = "gemini-3-flash-preview"
	Gemini25Pro       ModelID = "gemini-2.5-pro"
	Gemini25FlashLite ModelID = "gemini-2.5-flash-lite"
)

// LegacyModelIDs maps retired model ids to their current equivalent, so a
// config.json written before a rename keeps working instead of falling back to
// some unrelated default. Applied during agent validation.
var LegacyModelIDs = map[ModelID]ModelID{
	"gemini-2.5":       GeminiProLatest,
	"gemini-2.5-flash": GeminiFlashLatest,

	// The Code Assist clones of the two rolling aliases. Code Assist cannot
	// resolve rolling aliases at all (they 404), so these never worked —
	// point them at the nearest tier that does.
	"gemini-oauth.gemini-2.5":       GeminiCAPro,
	"gemini-oauth.gemini-2.5-flash": GeminiCAFlash,
}

var GeminiModels = map[ModelID]Model{
	// ---- rolling aliases -------------------------------------------------
	GeminiFlashLatest: {
		ID:          GeminiFlashLatest,
		Name:        "Gemini Flash (latest)",
		Description: "Rolling Flash alias — Google keeps it current, 1M ctx",
		Provider:    ProviderGemini,
		// GORILLA OVERRIDE: the 04-17 preview alias died in 2025, and
		// versioned 2.5 aliases are gated off for new accounts ("no
		// longer available to new users", verified 2026-07-19). The
		// rolling alias tracks whatever Google currently serves.
		APIModel:            "gemini-flash-latest",
		CanReason:           true,
		CostPer1MIn:         0.15,
		CostPer1MOut:        0.60,
		CostPer1MOutCached:  0.015, // cache-read ~= 10% of input (Google)
		ContextWindow:       1000000,
		DefaultMaxTokens:    50000,
		SupportsAttachments: true,
	},
	GeminiProLatest: {
		ID:          GeminiProLatest,
		Name:        "Gemini Pro (latest)",
		Description: "Rolling Pro alias — Google keeps it current, 1M ctx",
		Provider:    ProviderGemini,
		// GORILLA OVERRIDE 2026-07-22: gemini-2.5 was removed by Google (HTTP 404).
		// Use gemini-pro-latest (same rolling alias) instead.
		APIModel:            "gemini-pro-latest",
		CanReason:           true,
		CostPer1MIn:         1.25,
		CostPer1MOut:        10,
		CostPer1MOutCached:  0.125, // cache-read ~= 10% of input (Google)
		ContextWindow:       1000000,
		DefaultMaxTokens:    50000,
		SupportsAttachments: true,
	},
	GeminiFlashLiteLatest: {
		ID:                  GeminiFlashLiteLatest,
		Name:                "Gemini Flash Lite (latest)",
		Description:         "Rolling Flash-Lite alias — cheapest/fastest, 1M ctx",
		Provider:            ProviderGemini,
		APIModel:            "gemini-flash-lite-latest",
		CanReason:           true,
		CostPer1MIn:         0.30, // rolling → currently 3.5-flash-lite
		CostPer1MOut:        2.50,
		CostPer1MOutCached:  0.03, // cache-read ~= 10% of input (Google)
		ContextWindow:       1000000,
		DefaultMaxTokens:    16000,
		SupportsAttachments: true,
	},

	// GORILLA OVERRIDE: 3.6 Flash + 3.5 Flash-Lite verified live
	// against the Gemini API (ListModels + generateContent probe) on
	// 2026-07-21, the day Google announced them. 3.6 Flash is the new
	// workhorse (improved coding + computer use, fewer tool loops);
	// 3.5 Flash-Lite is the high-throughput / low-latency tier. The
	// announced "3.5 Flash Cyber" model is NOT registered here: a
	// ListModels probe returns nothing matching "cyber" — it is a
	// government/partner pilot gated off the public API, so adding
	// it would silently 404 at call time. Add it only after a live
	// id surfaces.
	// ---- Gemini 3.x (current generation) ---------------------------------
	Gemini36Flash: {
		ID:                  Gemini36Flash,
		Name:                "Gemini 3.6 Flash",
		Description:         "Newest Flash workhorse — coding + computer use, fewer tool loops, 1M ctx",
		Provider:            ProviderGemini,
		APIModel:            "gemini-3.6-flash",
		CanReason:           true,
		CostPer1MIn:         1.50,
		CostPer1MOut:        7.50,
		CostPer1MOutCached:  0.15, // cache-read ~= 10% of input (Google)
		ContextWindow:       1000000,
		DefaultMaxTokens:    50000,
		SupportsAttachments: true,
	},
	Gemini35FlashLite: {
		ID:                  Gemini35FlashLite,
		Name:                "Gemini 3.5 Flash Lite",
		Description:         "High-throughput / low-latency Flash-Lite — 350 tok/s, 1M ctx",
		Provider:            ProviderGemini,
		APIModel:            "gemini-3.5-flash-lite",
		CanReason:           true,
		CostPer1MIn:         0.30,
		CostPer1MOut:        2.50,
		CostPer1MOutCached:  0.03, // cache-read ~= 10% of input (Google)
		ContextWindow:       1000000,
		DefaultMaxTokens:    16000,
		SupportsAttachments: true,
	},
	Gemini3Pro: {
		ID:                  Gemini3Pro,
		Name:                "Gemini 3 Pro (preview)",
		Description:         "Google flagship — strongest reasoning, 1M ctx",
		Provider:            ProviderGemini,
		APIModel:            "gemini-3-pro-preview",
		CanReason:           true,
		CostPer1MIn:         2.00, // ≤200K ctx; $4/$18 above 200K
		CostPer1MOut:        12.00,
		CostPer1MOutCached:  0.2, // cache-read ~= 10% of input (Google)
		ContextWindow:       1000000,
		DefaultMaxTokens:    50000,
		SupportsAttachments: true,
	},
	Gemini31Pro: {
		ID:                  Gemini31Pro,
		Name:                "Gemini 3.1 Pro (preview)",
		Description:         "Gen-3.1 Pro — deep reasoning, 1M ctx",
		Provider:            ProviderGemini,
		APIModel:            "gemini-3.1-pro-preview",
		CanReason:           true,
		CostPer1MIn:         2.00, // ≤200K ctx; $4/$18 above 200K
		CostPer1MOut:        12.00,
		CostPer1MOutCached:  0.2, // cache-read ~= 10% of input (Google)
		ContextWindow:       1000000,
		DefaultMaxTokens:    50000,
		SupportsAttachments: true,
	},
	Gemini35Flash: {
		ID:                  Gemini35Flash,
		Name:                "Gemini 3.5 Flash",
		Description:         "Newest Flash — fast + strong general/coding, 1M ctx",
		Provider:            ProviderGemini,
		APIModel:            "gemini-3.5-flash",
		CanReason:           true,
		CostPer1MIn:         1.50,
		CostPer1MOut:        9.00,
		CostPer1MOutCached:  0.15, // cache-read ~= 10% of input (Google)
		ContextWindow:       1000000,
		DefaultMaxTokens:    50000,
		SupportsAttachments: true,
	},
	Gemini3Flash: {
		ID:                  Gemini3Flash,
		Name:                "Gemini 3 Flash (preview)",
		Description:         "Gen-3 Flash — fast, 1M ctx",
		Provider:            ProviderGemini,
		APIModel:            "gemini-3-flash-preview",
		CanReason:           true,
		CostPer1MIn:         0.50,
		CostPer1MOut:        3.00,
		CostPer1MOutCached:  0.05, // cache-read ~= 10% of input (Google)
		ContextWindow:       1000000,
		DefaultMaxTokens:    50000,
		SupportsAttachments: true,
	},
	Gemini31FlashLite: {
		ID:                  Gemini31FlashLite,
		Name:                "Gemini 3.1 Flash Lite",
		Description:         "Gen-3.1 Flash-Lite — cheapest/fastest gen-3, 1M ctx",
		Provider:            ProviderGemini,
		APIModel:            "gemini-3.1-flash-lite",
		CanReason:           true,
		CostPer1MIn:         0.20, // est — between 2.5 ($0.10/$0.40) and 3.5 flash-lite ($0.30/$2.50)
		CostPer1MOut:        1.00,
		CostPer1MOutCached:  0.02, // cache-read ~= 10% of input (Google)
		ContextWindow:       1000000,
		DefaultMaxTokens:    16000,
		SupportsAttachments: true,
	},

	// ---- Gemini 2.5 ------------------------------------------------------
	Gemini25Pro: {
		ID:                  Gemini25Pro,
		Name:                "Gemini 2.5 Pro",
		Description:         "Gemini 2.5 Pro — strong reasoning, 1M ctx",
		Provider:            ProviderGemini,
		APIModel:            "gemini-2.5-pro",
		CanReason:           true,
		CostPer1MIn:         1.25,
		CostPer1MOut:        10,
		CostPer1MOutCached:  0.125, // cache-read ~= 10% of input (Google)
		ContextWindow:       1000000,
		DefaultMaxTokens:    50000,
		SupportsAttachments: true,
	},
	Gemini25FlashLite: {
		ID:                  Gemini25FlashLite,
		Name:                "Gemini 2.5 Flash Lite",
		Description:         "Gemini 2.5 Flash-Lite — cheap + fast, 1M ctx",
		Provider:            ProviderGemini,
		APIModel:            "gemini-2.5-flash-lite",
		CanReason:           true,
		CostPer1MIn:         0.10,
		CostPer1MOut:        0.40,
		CostPer1MOutCached:  0.01, // cache-read ~= 10% of input (Google)
		ContextWindow:       1000000,
		DefaultMaxTokens:    16000,
		SupportsAttachments: true,
	},

	// ---- Gemini 2.0 ------------------------------------------------------
	Gemini20Flash: {
		ID:                  Gemini20Flash,
		Name:                "Gemini 2.0 Flash",
		Description:         "Gemini 2.0 Flash — fast, 1M ctx",
		Provider:            ProviderGemini,
		APIModel:            "gemini-2.0-flash",
		CostPer1MIn:         0.10,
		CostPer1MOut:        0.40,
		CostPer1MOutCached:  0.01, // cache-read ~= 10% of input (Google)
		ContextWindow:       1000000,
		DefaultMaxTokens:    6000,
		SupportsAttachments: true,
	},
	Gemini20FlashLite: {
		ID:                  Gemini20FlashLite,
		Name:                "Gemini 2.0 Flash Lite",
		Description:         "Gemini 2.0 Flash-Lite — cheapest 2.0, 1M ctx",
		Provider:            ProviderGemini,
		APIModel:            "gemini-2.0-flash-lite",
		CostPer1MIn:         0.05,
		CostPer1MOut:        0.30,
		CostPer1MOutCached:  0.005, // cache-read ~= 10% of input (Google)
		ContextWindow:       1000000,
		DefaultMaxTokens:    6000,
		SupportsAttachments: true,
	},
}
