package model

import "time"

type QuestionType string

const (
	QuestionTypeMultipleChoice   QuestionType = "multiple_choice"
	QuestionTypeMultipleResponse QuestionType = "multiple_response"
	QuestionTypeTrueFalse        QuestionType = "true_false"
	QuestionTypeEssay            QuestionType = "essay"
	QuestionTypeMatching         QuestionType = "matching"
	QuestionTypeShortAnswer      QuestionType = "short_answer"
)

type Exam struct {
	ID                     string         `json:"id"`
	Title                  string         `json:"title"`
	Description            string         `json:"description"`
	Duration               int            `json:"duration"`
	CreatedBy              string         `json:"created_by"`
	Status                 string         `json:"status"` // 'draft', 'published', 'closed'
	Token                  *string        `json:"token,omitempty"`
	IsPublished            bool           `json:"is_published"` // derived for Svelte JSON compatibility
	ResultsPublished       bool           `json:"results_published"`
	HasSubmitted           bool           `json:"has_submitted,omitempty"`
	PassingScore           int            `json:"passing_score"`
	Shuffle                bool           `json:"shuffle"`
	ShuffleOptions         bool           `json:"shuffle_options"`
	ShowScore              bool           `json:"show_score"`
	ShowExplanation        bool           `json:"show_explanation"`
	Lockdown               bool           `json:"lockdown"`
	StartTime              *time.Time     `json:"start_time,omitempty"`
	EndTime                *time.Time     `json:"end_time,omitempty"`
	Questions              []ExamQuestion `json:"questions,omitempty"`
	Participants           []string       `json:"participants,omitempty"`
	MaxAttempts            int            `json:"max_attempts"`
	ShowResultAfter        string         `json:"show_result_after"`
	ResultVisibility       string         `json:"result_visibility"`
	AttemptsCount          int            `json:"attempts_count,omitempty"`
	Cheated                bool           `json:"cheated"`
	ParticipantStatus      *string        `json:"participant_status,omitempty"`
	ParticipantStartedAt   *time.Time     `json:"participant_started_at,omitempty"`
	ParticipantSubmittedAt *time.Time     `json:"participant_submitted_at,omitempty"`
	RequiresToken          bool           `json:"requires_token"`
	MaxGrade               int            `json:"max_grade"`
	CreatedAt              time.Time      `json:"created_at"`
	UpdatedAt              time.Time      `json:"updated_at"`
}

type ExamQuestion struct {
	QuestionID string `json:"question_id"`
	Points     *int   `json:"points,omitempty"`
}

type Question struct {
	ID            string       `json:"id"`
	CreatedBy     string       `json:"created_by"`
	Type          QuestionType `json:"type"`
	Title         string       `json:"title"`
	Content       string       `json:"content"`
	DefaultPoints int          `json:"default_points"`
	Tags          []string     `json:"tags,omitempty"`
	IsActive      bool         `json:"is_active"`
	CreatedAt     time.Time    `json:"created_at"`
	UpdatedAt     time.Time    `json:"updated_at"`
}

type Option struct {
	ID         string `json:"id"`
	QuestionID string `json:"question_id"`
	Label      string `json:"label"`
	Text       string `json:"text"`
	IsCorrect  bool   `json:"is_correct"`
	Order      int    `json:"order"`
}

type MatchPair struct {
	ID         string `json:"id"`
	QuestionID string `json:"question_id"`
	LeftText   string `json:"left_text"`
	RightText  string `json:"right_text"`
	Order      int    `json:"order"`
}

type User struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	Password  string    `json:"-"`
	Role      string    `json:"role"`
	ClassName string    `json:"class_name"`
	IsActive  bool      `json:"is_active"`
	CreatedBy *string   `json:"created_by,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type StudentAnswer struct {
	ID               string     `json:"id"`
	ExamID           string     `json:"exam_id"`
	UserID           string     `json:"user_id"`
	QuestionID       string     `json:"question_id"`
	AnswerData       string     `json:"answer_data"` // raw JSON string
	Score            *int       `json:"score"`
	IsCorrect        *bool      `json:"is_correct"`
	Flagged          bool       `json:"flagged"`
	AnsweredAt       *time.Time `json:"answered_at,omitempty"`
	TimeSpentSeconds int        `json:"time_spent_seconds"`
}

type ExamResult struct {
	ExamID      string  `json:"exam_id"`
	UserID      string  `json:"user_id"`
	TotalScore  int     `json:"total_score"`
	Percentage  float64 `json:"percentage"`
	IsPassed    bool    `json:"is_passed"`
	IsPublished bool    `json:"is_published"`
}

type ExamSubmission struct {
	ID          string     `json:"id"`
	ExamID      string     `json:"exam_id"`
	UserID      string     `json:"user_id"`
	Answers     string     `json:"answers"`
	Score       *int       `json:"score"`
	StartedAt   time.Time  `json:"started_at"`
	SubmittedAt *time.Time `json:"submitted_at"`
}

type StudentOption struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Text  string `json:"text"`
}

type StudentMatchPair struct {
	ID        string `json:"id"`
	LeftText  string `json:"left_text"`
	RightText string `json:"right_text"`
}

type StudentQuestion struct {
	ID         string             `json:"id"`
	Type       QuestionType       `json:"type"`
	Title      string             `json:"title"`
	Content    string             `json:"content"`
	Points     int                `json:"points"`
	Options    []StudentOption    `json:"options"`
	MatchPairs []StudentMatchPair `json:"match_pairs"`
}

type StartExamResponse struct {
	Exam        Exam              `json:"exam"`
	Questions   []StudentQuestion `json:"questions"`
	DurationSec int               `json:"duration_sec"`
}

type DetailedStudentAnswer struct {
	Answer           string `json:"answer"`
	Flagged          bool   `json:"flagged"`
	TimeSpentSeconds int    `json:"time_spent_seconds"`
}

type ExamSubmissionRequest struct {
	Answers         map[string]string                `json:"answers"`
	DetailedAnswers map[string]DetailedStudentAnswer `json:"detailed_answers"`
}

type MonitoredParticipant struct {
	UserID          string     `json:"user_id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	ClassName       string     `json:"class_name"`
	ExamID          string     `json:"exam_id"`
	ExamTitle       string     `json:"exam_title"`
	Status          string     `json:"status"`
	LastHeartbeatAt *time.Time `json:"last_heartbeat_at"`
	IPAddress       *string    `json:"ip_address"`
	UserAgent       *string    `json:"user_agent"`
	CheatCount      int        `json:"cheat_count"`
	Cheated         bool       `json:"cheated"`
	Answered        int        `json:"answered"`
	Total           int        `json:"total"`
	Deadline        *time.Time `json:"deadline"`
	ExtraMinutes    int        `json:"extra_minutes"`
}
