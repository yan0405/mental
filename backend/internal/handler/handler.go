package handler

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"

	"languo/backend/internal/config"
	"languo/backend/internal/pkg/response"
	"languo/backend/internal/service"
)

type Handlers struct {
	service *service.Service
	config  *config.Config
}

func New(appService *service.Service, cfg *config.Config) *Handlers {
	return &Handlers{
		service: appService,
		config:  cfg,
	}
}

func (h *Handlers) Register(api *gin.RouterGroup) {
	api.POST("/auth/wechat-login", h.WechatLogin)
	api.POST("/auth/refresh", h.RefreshToken)
	api.POST("/auth/logout", h.Logout)

	api.GET("/users/me", h.CurrentUser)
	api.PUT("/users/me/profile", h.UpdateUserProfile)
	api.GET("/home/overview", h.HomeOverview)

	api.GET("/assessments", h.ListAssessments)
	api.GET("/assessments/:id", h.GetAssessment)
	api.POST("/assessment-sessions", h.CreateAssessmentSession)
	api.GET("/assessment-sessions/:sessionId", h.GetAssessmentSession)
	api.PUT("/assessment-sessions/:sessionId/answers", h.SaveAssessmentAnswer)
	api.POST("/assessment-sessions/:sessionId/submit", h.SubmitAssessmentSession)

	api.GET("/reports/latest", h.LatestReport)
	api.GET("/reports", h.Reports)
	api.GET("/reports/:id", h.ReportDetail)
	api.GET("/reports/trend", h.ReportTrend)

	api.GET("/resources", h.Resources)
	api.GET("/resources/:id", h.ResourceDetail)
	api.GET("/consultation/services", h.ConsultationServices)
	api.POST("/consultation/appointments", h.CreateConsultationAppointment)
	api.GET("/consultation/appointments", h.ConsultationAppointments)
}

func (h *Handlers) WechatLogin(c *gin.Context) {
	var req struct {
		Code string `json:"code"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid login request")
		return
	}

	response.OK(c, h.service.LoginWithWechatCode(req.Code))
}

func (h *Handlers) RefreshToken(c *gin.Context) {
	response.OK(c, gin.H{
		"accessToken": "mock-access-token",
	})
}

func (h *Handlers) Logout(c *gin.Context) {
	response.OK(c, gin.H{
		"loggedOut": true,
	})
}

func (h *Handlers) CurrentUser(c *gin.Context) {
	response.OK(c, h.service.CurrentUser())
}

func (h *Handlers) UpdateUserProfile(c *gin.Context) {
	response.OK(c, h.service.CurrentUser())
}

func (h *Handlers) HomeOverview(c *gin.Context) {
	response.OK(c, h.service.HomeOverview())
}

func (h *Handlers) ListAssessments(c *gin.Context) {
	response.OK(c, h.service.ListAssessments(c.Query("status")))
}

func (h *Handlers) GetAssessment(c *gin.Context) {
	id, err := parseID(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "invalid assessment id")
		return
	}

	for _, assessment := range h.service.ListAssessments("all") {
		if assessment.ID == id {
			response.OK(c, assessment)
			return
		}
	}
	response.NotFound(c, "assessment not found")
}

func (h *Handlers) CreateAssessmentSession(c *gin.Context) {
	var req struct {
		AssessmentID int64 `json:"assessmentId"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.AssessmentID == 0 {
		response.BadRequest(c, "invalid assessment id")
		return
	}

	response.Created(c, h.service.CreateAssessmentSession(req.AssessmentID))
}

func (h *Handlers) GetAssessmentSession(c *gin.Context) {
	session, err := h.service.GetAssessmentSession(c.Param("sessionId"))
	if err != nil {
		response.NotFound(c, "assessment session not found")
		return
	}

	response.OK(c, session)
}

func (h *Handlers) SaveAssessmentAnswer(c *gin.Context) {
	var req struct {
		QuestionID int64 `json:"questionId"`
		OptionID   int64 `json:"optionId"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.QuestionID == 0 || req.OptionID == 0 {
		response.BadRequest(c, "invalid answer request")
		return
	}

	err := h.service.SaveAssessmentAnswer(c.Param("sessionId"), req.QuestionID, req.OptionID)
	if errors.Is(err, service.ErrNotFound) {
		response.NotFound(c, "assessment session not found")
		return
	}
	if err != nil {
		response.InternalError(c, "save answer failed")
		return
	}

	response.OK(c, gin.H{"saved": true})
}

func (h *Handlers) SubmitAssessmentSession(c *gin.Context) {
	reportID, err := h.service.SubmitAssessmentSession(c.Param("sessionId"))
	if errors.Is(err, service.ErrNotFound) {
		response.NotFound(c, "assessment session not found")
		return
	}
	if err != nil {
		response.InternalError(c, "submit session failed")
		return
	}

	response.OK(c, gin.H{"reportId": reportID})
}

func (h *Handlers) LatestReport(c *gin.Context) {
	response.OK(c, h.service.LatestReport())
}

func (h *Handlers) Reports(c *gin.Context) {
	response.OK(c, h.service.Reports())
}

func (h *Handlers) ReportDetail(c *gin.Context) {
	response.OK(c, h.service.LatestReport())
}

func (h *Handlers) ReportTrend(c *gin.Context) {
	response.OK(c, h.service.LatestReport().Trend)
}

func (h *Handlers) Resources(c *gin.Context) {
	response.OK(c, h.service.Resources())
}

func (h *Handlers) ResourceDetail(c *gin.Context) {
	response.OK(c, gin.H{
		"id":      c.Param("id"),
		"title":   "心理资源详情",
		"content": "这里返回资源正文、音频地址或练习步骤。",
	})
}

func (h *Handlers) ConsultationServices(c *gin.Context) {
	response.OK(c, h.service.ConsultationServices())
}

func (h *Handlers) CreateConsultationAppointment(c *gin.Context) {
	var req struct {
		ServiceID       int64  `json:"serviceId"`
		AppointmentTime string `json:"appointmentTime"`
		Remark          string `json:"remark"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.ServiceID == 0 {
		response.BadRequest(c, "invalid appointment request")
		return
	}

	id := h.service.CreateConsultationAppointment(req.ServiceID, req.AppointmentTime, req.Remark)
	response.Created(c, gin.H{"id": id})
}

func (h *Handlers) ConsultationAppointments(c *gin.Context) {
	response.OK(c, []gin.H{})
}

func parseID(value string) (int64, error) {
	return strconv.ParseInt(value, 10, 64)
}
