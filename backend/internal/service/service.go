package service

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"languo/backend/internal/model"
)

var ErrNotFound = errors.New("not found")

type Service struct {
	db       *gorm.DB
	redis    *redis.Client
	mu       sync.Mutex
	sessions map[string]*model.AssessmentSession
}

func New(db *gorm.DB, redisClient *redis.Client) *Service {
	return &Service{
		db:       db,
		redis:    redisClient,
		sessions: make(map[string]*model.AssessmentSession),
	}
}

func (s *Service) LoginWithWechatCode(code string) model.LoginResponse {
	_ = code
	return model.LoginResponse{
		AccessToken:  "mock-access-token",
		RefreshToken: "mock-refresh-token",
		User:         mockUser(),
	}
}

func (s *Service) CurrentUser() model.UserProfile {
	return mockUser()
}

func (s *Service) HomeOverview() model.HomeOverview {
	return model.HomeOverview{
		User:        mockUser(),
		CurrentTask: mockTasks()[0],
		MentalIndex: model.MentalIndex{
			Score:     78,
			LevelText: "总体平稳",
			Trend: []model.ReportTrendPoint{
				{Date: "06-01", Score: 65},
				{Date: "06-08", Score: 70},
				{Date: "06-15", Score: 72},
				{Date: "06-20", Score: 78},
			},
		},
		PrivacyText: "个人结果仅你可见，企业仅查看匿名统计数据",
	}
}

func (s *Service) ListAssessments(status string) []model.AssessmentTask {
	tasks := mockTasks()
	if status == "" || status == "all" {
		return tasks
	}

	filtered := make([]model.AssessmentTask, 0, len(tasks))
	for _, task := range tasks {
		if string(task.Status) == status {
			filtered = append(filtered, task)
		}
	}
	return filtered
}

func (s *Service) CreateAssessmentSession(assessmentID int64) model.AssessmentSession {
	s.mu.Lock()
	defer s.mu.Unlock()

	sessionID := fmt.Sprintf("session-%d-%d", assessmentID, time.Now().UnixNano())
	session := model.AssessmentSession{
		SessionID:    sessionID,
		TaskID:       assessmentID,
		AssessmentID: assessmentID,
		Status:       model.AssessmentStatusInProgress,
		CurrentIndex: 0,
		Answers: map[int64]int64{
			101: 4,
		},
		Questions: mockQuestions(),
	}

	s.sessions[sessionID] = &session
	return session
}

func (s *Service) GetAssessmentSession(sessionID string) (model.AssessmentSession, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if session, ok := s.sessions[sessionID]; ok {
		return *session, nil
	}

	session := model.AssessmentSession{
		SessionID:    sessionID,
		TaskID:       1,
		AssessmentID: 1,
		Status:       model.AssessmentStatusInProgress,
		CurrentIndex: 0,
		Answers:      map[int64]int64{101: 4},
		Questions:    mockQuestions(),
	}
	s.sessions[sessionID] = &session
	return session, nil
}

func (s *Service) SaveAssessmentAnswer(sessionID string, questionID int64, optionID int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	session, ok := s.sessions[sessionID]
	if !ok {
		return ErrNotFound
	}

	if session.Answers == nil {
		session.Answers = make(map[int64]int64)
	}
	session.Answers[questionID] = optionID
	return nil
}

func (s *Service) SubmitAssessmentSession(sessionID string) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	session, ok := s.sessions[sessionID]
	if !ok {
		return 0, ErrNotFound
	}

	session.Status = model.AssessmentStatusCompleted
	return 1, nil
}

func (s *Service) LatestReport() model.Report {
	return mockReport()
}

func (s *Service) Reports() []model.Report {
	return []model.Report{mockReport()}
}

func (s *Service) Resources() []model.PsychologyResource {
	return []model.PsychologyResource{
		{
			ID:            1,
			Title:         "5 分钟呼吸练习",
			Summary:       "短暂正念，放松身心",
			CoverTone:     "blue",
			DurationText:  "2.3w 人学习",
			ViewCountText: "音频",
			Type:          "audio",
		},
		{
			ID:            2,
			Title:         "压力管理文章",
			Summary:       "识别压力，科学应对",
			CoverTone:     "orange",
			DurationText:  "1.8w 阅读",
			ViewCountText: "文章",
			Type:          "article",
		},
		{
			ID:            3,
			Title:         "改善睡眠指南",
			Summary:       "提升睡眠质量的小技巧",
			CoverTone:     "purple",
			DurationText:  "3.1w 阅读",
			ViewCountText: "指南",
			Type:          "guide",
		},
	}
}

func (s *Service) ConsultationServices() []model.ConsultationService {
	return []model.ConsultationService{
		{
			ID:         1,
			Title:      "EAP 咨询预约",
			Summary:    "专业心理师提供内部服务",
			ActionText: "预约",
		},
	}
}

func (s *Service) CreateConsultationAppointment(serviceID int64, appointmentTime string, remark string) int64 {
	_, _, _ = serviceID, appointmentTime, remark
	return time.Now().Unix()
}

func mockUser() model.UserProfile {
	return model.UserProfile{
		ID:          1,
		Nickname:    "李明",
		AvatarURL:   "",
		CompanyName: "蓝果科技",
		Department:  "产品部",
		Position:    "产品经理",
	}
}

func mockTasks() []model.AssessmentTask {
	return []model.AssessmentTask{
		{
			ID:               1,
			Title:            "职场心理健康测评",
			Description:      "了解你的工作压力、情绪状态和心理健康水平",
			EstimatedMinutes: 6,
			QuestionCount:    36,
			Deadline:         "2026.07.15",
			Status:           model.AssessmentStatusInProgress,
			Progress:         68,
		},
		{
			ID:               2,
			Title:            "压力状态测评",
			Description:      "评估近期压力水平和应对方式",
			EstimatedMinutes: 5,
			QuestionCount:    24,
			Deadline:         "2026.07.20",
			Status:           model.AssessmentStatusNotStarted,
			Progress:         0,
		},
		{
			ID:               3,
			Title:            "睡眠恢复力测评",
			Description:      "了解睡眠质量、恢复状态和疲劳风险",
			EstimatedMinutes: 4,
			QuestionCount:    18,
			Deadline:         "2026.06.30",
			Status:           model.AssessmentStatusCompleted,
			Progress:         100,
		},
	}
}

func mockQuestions() []model.AssessmentQuestion {
	options := func(start int64, reverse bool) []model.AssessmentOption {
		scores := []int{1, 2, 3, 4, 5}
		if reverse {
			scores = []int{5, 4, 3, 2, 1}
		}
		return []model.AssessmentOption{
			{ID: start, Label: "A", Content: "完全不符合", Score: scores[0]},
			{ID: start + 1, Label: "B", Content: "比较不符合", Score: scores[1]},
			{ID: start + 2, Label: "C", Content: "不确定", Score: scores[2]},
			{ID: start + 3, Label: "D", Content: "比较符合", Score: scores[3]},
			{ID: start + 4, Label: "E", Content: "完全符合", Score: scores[4]},
		}
	}

	return []model.AssessmentQuestion{
		{ID: 101, Order: 1, Content: "过去两周，我感到工作压力较大", Dimension: "pressure", Options: options(1, false)},
		{ID: 102, Order: 2, Content: "我能在下班后较快从工作状态中恢复", Dimension: "recovery", Options: options(6, true)},
		{ID: 103, Order: 3, Content: "遇到困难时，我能得到同事或朋友的支持", Dimension: "support", Options: options(11, true)},
		{ID: 104, Order: 4, Content: "我最近容易因为小事感到烦躁", Dimension: "emotion", Options: options(16, false)},
		{ID: 105, Order: 5, Content: "我对当前工作仍然保持投入和兴趣", Dimension: "burnout", Options: options(21, true)},
	}
}

func mockReport() model.Report {
	return model.Report{
		ID:              1,
		Date:            "2026-06-20",
		AssessmentTitle: "职场心理健康测评",
		TotalScore:      78,
		MaxScore:         100,
		LevelText:       "总体平稳",
		Summary:         "近期整体心理状态较稳定，压力处于中等水平。建议继续保持规律作息，并关注工作恢复感。",
		Dimensions: []model.ReportDimension{
			{Code: "pressure", Name: "压力水平", Score: 64, Level: model.ReportLevelMedium, Description: "中等"},
			{Code: "emotion", Name: "情绪稳定性", Score: 82, Level: model.ReportLevelNormal, Description: "良好"},
			{Code: "recovery", Name: "睡眠恢复", Score: 58, Level: model.ReportLevelMedium, Description: "偏低"},
			{Code: "burnout", Name: "工作倦怠", Score: 72, Level: model.ReportLevelNormal, Description: "稳定"},
			{Code: "support", Name: "社会支持", Score: 86, Level: model.ReportLevelNormal, Description: "良好"},
		},
		Trend: []model.ReportTrendPoint{
			{Date: "06-01", Score: 65},
			{Date: "06-08", Score: 70},
			{Date: "06-15", Score: 72},
			{Date: "06-20", Score: 78},
		},
	}
}
