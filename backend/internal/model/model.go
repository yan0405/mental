package model

type UserProfile struct {
	ID          int64  `json:"id"`
	Nickname    string `json:"nickname"`
	AvatarURL   string `json:"avatarUrl"`
	CompanyName string `json:"companyName"`
	Department  string `json:"department"`
	Position    string `json:"position"`
}

type AssessmentStatus string

const (
	AssessmentStatusNotStarted AssessmentStatus = "not_started"
	AssessmentStatusInProgress AssessmentStatus = "in_progress"
	AssessmentStatusCompleted  AssessmentStatus = "completed"
)

type AssessmentTask struct {
	ID               int64            `json:"id"`
	Title            string           `json:"title"`
	Description      string           `json:"description"`
	EstimatedMinutes int              `json:"estimatedMinutes"`
	QuestionCount    int              `json:"questionCount"`
	Deadline         string           `json:"deadline"`
	Status           AssessmentStatus `json:"status"`
	Progress         int              `json:"progress"`
}

type AssessmentOption struct {
	ID      int64  `json:"id"`
	Label   string `json:"label"`
	Content string `json:"content"`
	Score   int    `json:"score"`
}

type AssessmentQuestion struct {
	ID        int64              `json:"id"`
	Order     int                `json:"order"`
	Content   string             `json:"content"`
	Dimension string             `json:"dimension"`
	Options   []AssessmentOption `json:"options"`
}

type AssessmentSession struct {
	SessionID    string           `json:"sessionId"`
	TaskID       int64            `json:"taskId"`
	AssessmentID int64            `json:"assessmentId"`
	Status       AssessmentStatus `json:"status"`
	CurrentIndex int              `json:"currentIndex"`
	Answers      map[int64]int64  `json:"answers"`
	Questions    []AssessmentQuestion `json:"questions"`
}

type HomeOverview struct {
	User        UserProfile    `json:"user"`
	CurrentTask AssessmentTask `json:"currentTask"`
	MentalIndex MentalIndex    `json:"mentalIndex"`
	PrivacyText string         `json:"privacyText"`
}

type MentalIndex struct {
	Score     int                `json:"score"`
	LevelText string             `json:"levelText"`
	Trend     []ReportTrendPoint `json:"trend"`
}

type ReportLevel string

const (
	ReportLevelLow    ReportLevel = "low"
	ReportLevelNormal ReportLevel = "normal"
	ReportLevelMedium ReportLevel = "medium"
	ReportLevelHigh   ReportLevel = "high"
)

type ReportDimension struct {
	Code        string      `json:"code"`
	Name        string      `json:"name"`
	Score       int         `json:"score"`
	Level       ReportLevel `json:"level"`
	Description string      `json:"description"`
}

type ReportTrendPoint struct {
	Date  string `json:"date"`
	Score int    `json:"score"`
}

type Report struct {
	ID              int64             `json:"id"`
	Date            string            `json:"date"`
	AssessmentTitle string            `json:"assessmentTitle"`
	TotalScore      int               `json:"totalScore"`
	MaxScore         int               `json:"maxScore"`
	LevelText       string            `json:"levelText"`
	Summary         string            `json:"summary"`
	Dimensions      []ReportDimension `json:"dimensions"`
	Trend           []ReportTrendPoint `json:"trend"`
}

type PsychologyResource struct {
	ID            int64  `json:"id"`
	Title         string `json:"title"`
	Summary       string `json:"summary"`
	CoverTone     string `json:"coverTone"`
	DurationText  string `json:"durationText"`
	ViewCountText string `json:"viewCountText"`
	Type          string `json:"type"`
}

type ConsultationService struct {
	ID         int64  `json:"id"`
	Title      string `json:"title"`
	Summary    string `json:"summary"`
	ActionText string `json:"actionText"`
}

type LoginResponse struct {
	AccessToken  string      `json:"accessToken"`
	RefreshToken string      `json:"refreshToken"`
	User         UserProfile `json:"user"`
}
