package domain

type ReaderStatistics struct {
	Articles          int `json:"articles"`
	Favorites         int `json:"favorites"`
	Analyzed          int `json:"analyzed"`
	Reading           int `json:"reading"`
	Read              int `json:"read"`
	Revisit           int `json:"revisit"`
	Notes             int `json:"notes"`
	OpenQuestions     int `json:"openQuestions"`
	OpenActions       int `json:"openActions"`
	MasteredRecords   int `json:"masteredRecords"`
	VerifiedPractices int `json:"verifiedPractices"`
}

type ProfileTopic struct {
	Category  string `json:"category"`
	Articles  int    `json:"articles"`
	Favorites int    `json:"favorites"`
	Read      int    `json:"read"`
}

type ProfileTag struct {
	Name      string             `json:"name"`
	Articles  int                `json:"articles"`
	Favorites int                `json:"favorites"`
	Notes     int                `json:"notes"`
	Sources   []ProfileTagSource `json:"sources,omitempty"`
}

type ProfileTagSource struct {
	ArticleID    string `json:"articleId"`
	ArticleTitle string `json:"articleTitle"`
	NoteID       string `json:"noteId,omitempty"`
}

type ProfileNote struct {
	ID           string `json:"id"`
	ArticleID    string `json:"articleId"`
	ArticleTitle string `json:"articleTitle"`
	Title        string `json:"title"`
	Kind         string `json:"kind"`
	Completed    bool   `json:"completed"`
	UpdatedAt    string `json:"updatedAt"`
}

type ProfileFeedback struct {
	ArticleID    string          `json:"articleId"`
	ArticleTitle string          `json:"articleTitle"`
	Feedback     ReadingFeedback `json:"feedback"`
}

type ProfileArticle struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Status    string `json:"status"`
	UpdatedAt string `json:"updatedAt"`
}

type ReaderProfile struct {
	Preferences ReadingPreferences `json:"preferences"`
	Statistics  ReaderStatistics   `json:"statistics"`
	Topics      []ProfileTopic     `json:"topics"`
	Tags        []ProfileTag       `json:"tags"`
	RecentNotes []ProfileNote      `json:"recentNotes"`
	Feedback    []ProfileFeedback  `json:"feedback"`
	Review      []ProfileArticle   `json:"review"`
	CreatedAt   string             `json:"createdAt"`
}

type ProfileInterest struct {
	Name       string `json:"name"`
	Reason     string `json:"reason"`
	SourceKind string `json:"sourceKind"`
	SourceID   string `json:"sourceId"`
}

type ReaderInsight struct {
	ID        string            `json:"id"`
	Markdown  string            `json:"markdown"`
	Interests []ProfileInterest `json:"interests"`
	Profile   ReaderProfile     `json:"profile"`
	ModelName string            `json:"modelName"`
	CreatedAt string            `json:"createdAt"`
}

type ReaderInsightItem struct {
	ID        string `json:"id"`
	ModelName string `json:"modelName"`
	CreatedAt string `json:"createdAt"`
}
