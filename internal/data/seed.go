package data

// ─── TYPEN ──────────────────────────────────────────────────────────────────
// Diese Structs spiegeln die Zod-Schemas im Frontend wider:
// Frontend: src/features/courses/schemas/course.schema.ts

type Activity struct {
	ID              string `json:"id"`
	Title           string `json:"title"`
	Type            string `json:"type"` // "video" | "quiz" | "text" | "exercise"
	DurationMinutes *int   `json:"durationMinutes"` // Pointer = nullable
}

type LearningUnit struct {
	ID         string     `json:"id"`
	Title      string     `json:"title"`
	Activities []Activity `json:"activities"`
}

type Module struct {
	ID            string         `json:"id"`
	Title         string         `json:"title"`
	Description   *string        `json:"description"` // Pointer = nullable
	LearningUnits []LearningUnit `json:"learningUnits"`
}

type Course struct {
	ID              string   `json:"id"`
	Title           string   `json:"title"`
	Description     *string  `json:"description"`     // Pointer = nullable
	PreviewImageURL *string  `json:"previewImageUrl"` // Pointer = nullable
	Modules         []Module `json:"modules"`
}

// ─── HILFSFUNKTIONEN ────────────────────────────────────────────────────────

func strPtr(s string) *string { return &s }
func intPtr(i int) *int       { return &i }

// ─── MOCK-DATEN ─────────────────────────────────────────────────────────────

var Courses = []Course{
	{
		ID:              "c1",
		Title:           "React Grundlagen",
		Description:     strPtr("Lerne die Grundlagen von React mit TypeScript"),
		PreviewImageURL: nil,
		Modules: []Module{
			{
				ID:          "m1",
				Title:       "Einführung",
				Description: strPtr("Erste Schritte mit React"),
				LearningUnits: []LearningUnit{
					{
						ID:    "lu1",
						Title: "Was ist React?",
						Activities: []Activity{
							{ID: "a1", Title: "Einführungsvideo", Type: "video", DurationMinutes: intPtr(15)},
							{ID: "a2", Title: "Quiz: React Basics", Type: "quiz", DurationMinutes: intPtr(5)},
						},
					},
					{
						ID:    "lu2",
						Title: "Komponenten und Props",
						Activities: []Activity{
							{ID: "a3", Title: "Komponenten erklärt", Type: "video", DurationMinutes: intPtr(20)},
							{ID: "a4", Title: "Übung: Erste Komponente", Type: "exercise", DurationMinutes: intPtr(30)},
						},
					},
				},
			},
			{
				ID:          "m2",
				Title:       "State Management",
				Description: strPtr("useState, useEffect und React Query"),
				LearningUnits: []LearningUnit{
					{
						ID:    "lu3",
						Title: "useState verstehen",
						Activities: []Activity{
							{ID: "a5", Title: "State erklärt", Type: "text", DurationMinutes: nil},
							{ID: "a6", Title: "Counter-Übung", Type: "exercise", DurationMinutes: intPtr(15)},
						},
					},
				},
			},
		},
	},
	{
		ID:              "c2",
		Title:           "TypeScript für Fortgeschrittene",
		Description:     strPtr("Advanced TypeScript: Generics, Discriminated Unions, Utility Types"),
		PreviewImageURL: nil,
		Modules: []Module{
			{
				ID:          "m3",
				Title:       "Generics",
				Description: strPtr("Typen parametrisieren"),
				LearningUnits: []LearningUnit{
					{
						ID:    "lu4",
						Title: "Generics Grundlagen",
						Activities: []Activity{
							{ID: "a7", Title: "Generics erklärt", Type: "video", DurationMinutes: intPtr(25)},
						},
					},
				},
			},
		},
	},
	{
		ID:              "c3",
		Title:           "Webdesign mit CSS",
		Description:     strPtr("Modernes CSS: Flexbox, Grid, Custom Properties"),
		PreviewImageURL: nil,
		Modules:         []Module{},
	},
}

// ─── CONFIG ──────────────────────────────────────────────────────────────────
// Spiegelt den FeatureFlag-Typ in:
// Frontend: src/shared/types/common.ts

type AppConfig struct {
	FeatureFlags map[string]bool `json:"featureFlags"`
}

var Config = AppConfig{
	FeatureFlags: map[string]bool{
		"liveStream":                false,
		"mediaLibrary":              false,
		"jobOffers":                 false,
		"recruitment":               false,
		"certificates":              true,
		"participationCertificates": true,
		"presencesAndAbsences":      false,
		"faq":                       true,
		"interactiveExercises":      false,
		"yourProfile":               true,
		"dataSecurity":              true,
		"campus":                    false,
		"learningCompanionChat":     false,
	},
}
